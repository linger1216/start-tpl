package task

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
	filesvc "stacktpl/server/internal/service/file"
)

// AttachmentURLResult 是任务附件的访问地址与元数据。
type AttachmentURLResult struct {
	URL         string  `json:"url"`
	OriginName  string  `json:"originName"`
	ContentType *string `json:"contentType"`
	Size        int64   `json:"size"`
	Ext         *string `json:"ext"`
}

// CanReadTaskAttachment 判断文件是否属于任务可读范围:
// 整棵任务树 payload、当前任务评论、当前任务填报 draft/synced、直属子任务 synced。
func CanReadTaskAttachment(ctx context.Context, taskID, userID, fileID string) (bool, error) {
	task, err := loadTaskRecord(ctx, taskID)
	if err != nil {
		return false, err
	}
	readable, err := CanRead(ctx, task.Entity.Id, task.Entity.CreatorId, task.Entity.ExecutorId, userID)
	if err != nil {
		return false, err
	}
	if !readable {
		return false, gerror.NewCode(consts.CodeForbidden, "无权查看这条任务")
	}
	family, err := loadTaskFamily(ctx, task)
	if err != nil {
		return false, err
	}
	return attachmentInTaskTree(ctx, task.Entity, family, fileID)
}

// GetTaskAttachmentURL 在任务可读且附件归属校验通过后签发访问地址。
func GetTaskAttachmentURL(
	ctx context.Context, userID, taskID, fileID string, download bool,
) (*AttachmentURLResult, error) {
	task, err := loadTaskRecord(ctx, taskID)
	if err != nil {
		return nil, err
	}
	readable, err := CanRead(ctx, task.Entity.Id, task.Entity.CreatorId, task.Entity.ExecutorId, userID)
	if err != nil {
		return nil, err
	}
	if !readable {
		return nil, gerror.NewCode(consts.CodeForbidden, "无权查看这条任务")
	}
	family, err := loadTaskFamily(ctx, task)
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
	result, err := filesvc.URL(ctx, fileID, download)
	if err != nil {
		return nil, err
	}
	return &AttachmentURLResult{
		URL: result.URL, OriginName: result.OriginName,
		ContentType: ptrString(result.ContentType),
		Size:        record[fileCols.Size].Int64(),
		Ext:         ptrString(record[fileCols.Ext].String()),
	}, nil
}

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

func commentRefAlive(ctx context.Context, taskID, commentID string) (bool, error) {
	cols := dao.TcComment.Columns()
	count, err := dao.TcComment.Ctx(ctx).
		Where(cols.Id, commentID).
		Where(cols.TaskId, taskID).
		WhereNull(cols.DeletedAt).
		Count()
	return count > 0, err
}

func reportRefAlive(ctx context.Context, taskID string) (bool, error) {
	cols := dao.TcTaskReport.Columns()
	count, err := dao.TcTaskReport.Ctx(ctx).
		Where(cols.TaskId, taskID).
		WhereNull(cols.DeletedAt).
		Count()
	return count > 0, err
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
