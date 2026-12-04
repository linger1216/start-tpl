// Package task 的任务附件归属判定与访问地址签发。
//
// 唯一真源是 tc_attachment_ref：file_id + task_id + source_type + source_id。
// payload/评论/填报里的附件 ID 只是引用副本，鉴权时不回扫 JSON，避免出现
// 「JSON 里有、引用表里没有」的越权读取。source_type 约定：
//   - task          任务内容区（整棵任务树内可读）
//   - comment       任务评论（仅当前任务，且评论未删除）
//   - report_draft  当前任务填报草稿
//   - report_synced 当前任务或直属子任务的已提交填报
//
// 父任务可直接读子任务 synced 附件，用于汇总；其余来源必须同任务。
package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/model/entity"
	filesvc "stacktpl/server/internal/service/file"
)

// GetTaskAttachmentURL 在任务可读且附件归属校验通过后签发访问地址。
//
// 双重校验：先确认文件被任务树中的引用表记录，再确认文件处于 READY 状态。
// 未完成上传的文件不签发地址，避免把半成品对象暴露给前端；归属不存在时
// 统一返回 CodeNotFound，不区分「文件不存在」与「不属于该任务」。
func GetTaskAttachmentURL(
	ctx context.Context, userID, taskID, fileID string, download bool,
) (*FileURLResult, error) {
	task, err := loadReadableTask(ctx, userID, taskID)
	if err != nil {
		return nil, err
	}
	cols := dao.TcTask.Columns()
	family, err := walkTaskDescendants(ctx, nil, task, false, true, cols.CreatedAt, cols.Id)
	if err != nil {
		return nil, err
	}
	owned, err := attachmentInTaskTree(ctx, task.Entity, family, fileID)
	if err != nil {
		return nil, err
	}
	if !owned {
		return nil, gerror.NewCode(consts.CodeNotFound, "附件不存在")
	}
	fileCols := dao.SysFile.Columns()
	record, err := dao.SysFile.Ctx(ctx).Where(fileCols.Id, fileID).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() || record[fileCols.FileStatus].Int() != filesvc.FileStatusReady {
		return nil, gerror.NewCode(consts.CodeNotFound, "附件不存在或还没上传完成")
	}
	return fileURLResultOf(ctx, fileID, record, download)
}

// fileURLResultOf 签发文件访问地址并拼装任务域返回结构。
// fileID 必须已通过归属与状态校验；record 是 sys_file 行，用于取 size/ext
// 等元数据，避免重复查库。返回的 URL 是短期签名地址，调用方不应缓存。
// 错误只来自签发失败（存储不可用/对象缺失），属于 5xx 或 404 语义。
func fileURLResultOf(
	ctx context.Context, fileID string, record gdb.Record, download bool,
) (*FileURLResult, error) {
	result, err := filesvc.URL(ctx, fileID, download)
	if err != nil {
		return nil, err
	}
	cols := dao.SysFile.Columns()
	return &FileURLResult{
		URL: result.URL, OriginName: result.OriginName,
		ContentType: convert.Optional(result.ContentType),
		Size:        record[cols.Size].Int64(),
		Ext:         convert.Optional(record[cols.Ext].String()),
	}, nil
}

// attachmentInTaskTree 在任务树范围内检查引用。
// family 是已加载的完整任务族（当前任务与全部后代，由 walkTaskDescendants
// 广度优先展开）；directSet 只含直属子任务，专门用于 report_synced 的
// 可见范围——父任务可读所有后代的 task 附件，却只汇总直属子任务的填报。
// 引用表是唯一真源，绝不回退扫描 payload/评论/填报 JSON。
func attachmentInTaskTree(
	ctx context.Context, task entity.TcTask, family []taskRecord, fileID string,
) (bool, error) {
	if strings.TrimSpace(fileID) == "" {
		return false, nil
	}
	familyIDs := make([]string, 0, len(family))
	familySet := make(map[string]bool, len(family))
	directSet := map[string]bool{}
	for _, row := range family {
		familyIDs = append(familyIDs, row.Entity.Id)
		familySet[row.Entity.Id] = true
		if row.Entity.ParentId == task.Id {
			directSet[row.Entity.Id] = true
		}
	}
	refs, err := attachmentRefsOf(ctx, fileID, familyIDs)
	if err != nil {
		return false, err
	}
	// 引用表是附件归属的唯一真源;不回退扫描 payload/评论/填报 JSON。
	for _, ref := range refs {
		allowed, refErr := attachmentRefAllowed(ctx, ref, task.Id, familySet, directSet)
		if refErr != nil {
			return false, refErr
		}
		if allowed {
			return true, nil
		}
	}
	return false, nil
}

type attachmentRef struct {
	TaskId     string
	SourceType string
	SourceId   string
}

// attachmentRefsOf 批量读取文件在任务族内的有效引用。
// 查询按 file_id + task_id 收窄，避免用文件 ID 反查全表。
func attachmentRefsOf(ctx context.Context, fileID string, familyIDs []string) ([]attachmentRef, error) {
	cols := dao.TcAttachmentRef.Columns()
	records, err := dao.TcAttachmentRef.Ctx(ctx).
		Where(cols.FileId, fileID).
		WhereIn(cols.TaskId, familyIDs).
		WhereNull(cols.DeletedAt).
		Fields(cols.TaskId, cols.SourceType, cols.SourceId).
		All()
	if err != nil {
		return nil, err
	}
	refs := make([]attachmentRef, 0, len(records))
	for _, record := range records {
		refs = append(refs, attachmentRef{
			TaskId:     record[cols.TaskId].String(),
			SourceType: record[cols.SourceType].String(),
			SourceId:   record[cols.SourceId].String(),
		})
	}
	return refs, nil
}

// attachmentRefAllowed 按 source_type 判定引用是否在调用者可见范围内。
// 未知来源（如 report_template）一律拒绝：宁可少放行，也不因新增来源类型
// 忘记补规则而扩大可见范围。
func attachmentRefAllowed(
	ctx context.Context, ref attachmentRef, taskID string, familySet, directSet map[string]bool,
) (bool, error) {
	switch ref.SourceType {
	case "task":
		return familySet[ref.TaskId], nil
	case "comment":
		if ref.TaskId != taskID {
			return false, nil
		}
		return commentRefAlive(ctx, ref.TaskId, ref.SourceId)
	case "report_draft":
		if ref.TaskId != taskID {
			return false, nil
		}
		return reportRefAlive(ctx, ref.TaskId)
	case "report_synced":
		if ref.TaskId != taskID && !directSet[ref.TaskId] {
			return false, nil
		}
		return reportRefAlive(ctx, ref.TaskId)
	default:
		// report_template 等未知来源类型不参与任务附件放行,直接拒绝。
		return false, nil
	}
}

// commentRefAlive 确认评论仍属于该任务且未软删；评论删除后其附件不再放行。
func commentRefAlive(ctx context.Context, taskID, commentID string) (bool, error) {
	cols := dao.TcComment.Columns()
	count, err := dao.TcComment.Ctx(ctx).
		Where(cols.Id, commentID).
		Where(cols.TaskId, taskID).
		WhereNull(cols.DeletedAt).
		Count()
	return count > 0, err
}

// reportRefAlive 确认任务填报行仍存在且未软删；填报被清空后附件失效。
func reportRefAlive(ctx context.Context, taskID string) (bool, error) {
	cols := dao.TcTaskReport.Columns()
	count, err := dao.TcTaskReport.Ctx(ctx).
		Where(cols.TaskId, taskID).
		WhereNull(cols.DeletedAt).
		Count()
	return count > 0, err
}
