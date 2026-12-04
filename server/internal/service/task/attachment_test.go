package task_test

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/storage"
	"stacktpl/server/internal/model/do"
	tasksvc "stacktpl/server/internal/service/task"
)

func insertTaskAttachmentRef(
	t *testing.T, ctx context.Context, taskID, sourceType, sourceID, fileID string,
) {
	t.Helper()
	if _, err := dao.TcAttachmentRef.Ctx(ctx).Data(do.TcAttachmentRef{
		Id: ids.New(), TaskId: taskID, SourceType: sourceType, SourceId: sourceID,
		FileId: fileID, Sort: 0, Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("写入附件引用 %s/%s: %v", sourceType, sourceID, err)
	}
}

func insertTaskAttachmentComment(t *testing.T, ctx context.Context, taskID, authorID string) string {
	t.Helper()
	commentID := ids.New()
	if _, err := dao.TcComment.Ctx(ctx).Data(do.TcComment{
		Id: commentID, TaskId: taskID, AuthorId: authorID, Content: "附件鉴权评论",
		Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建附件鉴权评论: %v", err)
	}
	return commentID
}

func insertTaskAttachmentReport(t *testing.T, ctx context.Context, taskID string) {
	t.Helper()
	if _, err := dao.TcTaskReport.Ctx(ctx).Data(do.TcTaskReport{
		Id: ids.New(), TaskId: taskID, Draft: `[]`, Revision: 0, Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("创建任务 %s 填报行: %v", taskID, err)
	}
}

func assertTaskAttachmentReadable(
	t *testing.T, ctx context.Context, taskID, userID, fileID string, want bool,
) {
	t.Helper()
	// 用签发入口复核归属:不可读或未被引用返回 404;存储未配置时 CodeUnavailable
	// 仍发生在归属校验之后,按「可读」处理。
	_, err := tasksvc.GetTaskAttachmentURL(ctx, userID, taskID, fileID, false)
	got := err == nil || gerror.Code(err).Code() == consts.CodeUnavailable.Code()
	if err != nil && gerror.Code(err).Code() != consts.CodeNotFound.Code() &&
		gerror.Code(err).Code() != consts.CodeUnavailable.Code() {
		t.Fatalf("附件鉴权出错: %v", err)
	}
	if got != want {
		t.Fatalf("附件鉴权 file=%s = %v, want %v", fileID, got, want)
	}
}

// TestTaskAttachmentReadUsesAttachmentRefsOnly 锁定 ref-only 口径:
// 只认 tc_attachment_ref,不再回退扫描 payload/评论/填报 JSON。
func TestTaskAttachmentReadUsesAttachmentRefsOnly(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "附件鉴权创建者")

	rootID, directID, grandID := ids.New(), ids.New(), ids.New()
	payloadOnlyFile := insertOwnedTaskFile(t, ctx, "仅 payload 引用.txt", creator)
	rootPayload := marshalTaskPayload(t, map[string]any{
		"workflow":    workflowPayload(),
		"attachments": []string{payloadOnlyFile},
	})
	plainPayload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, rootID, "附件鉴权根任务", "", creator, creator, "open", rootPayload, nil, nil)
	insertTaskRow(t, ctx, directID, "附件鉴权子任务", rootID, creator, creator, "open", plainPayload, nil, nil)
	insertTaskRow(t, ctx, grandID, "附件鉴权孙任务", directID, creator, creator, "open", plainPayload, nil, nil)
	cleanupTaskRows(t, ctx, rootID, directID, grandID)

	// payload 里有附件 ID 但没有引用行:必须拒绝。
	assertTaskAttachmentReadable(t, ctx, rootID, creator, payloadOnlyFile, false)

	taskFile := insertOwnedTaskFile(t, ctx, "任务引用.txt", creator)
	insertTaskAttachmentRef(t, ctx, rootID, "task", rootID, taskFile)
	assertTaskAttachmentReadable(t, ctx, rootID, creator, taskFile, true)

	commentFile := insertOwnedTaskFile(t, ctx, "评论引用.txt", creator)
	commentID := insertTaskAttachmentComment(t, ctx, rootID, creator)
	insertTaskAttachmentRef(t, ctx, rootID, "comment", commentID, commentFile)
	assertTaskAttachmentReadable(t, ctx, rootID, creator, commentFile, true)

	rootDraftFile := insertOwnedTaskFile(t, ctx, "根草稿引用.txt", creator)
	insertTaskAttachmentReport(t, ctx, rootID)
	insertTaskAttachmentRef(t, ctx, rootID, "report_draft", rootID, rootDraftFile)
	assertTaskAttachmentReadable(t, ctx, rootID, creator, rootDraftFile, true)

	rootSyncedFile := insertOwnedTaskFile(t, ctx, "根同步引用.txt", creator)
	insertTaskAttachmentRef(t, ctx, rootID, "report_synced", rootID, rootSyncedFile)
	assertTaskAttachmentReadable(t, ctx, rootID, creator, rootSyncedFile, true)

	directSyncedFile := insertOwnedTaskFile(t, ctx, "直属子同步引用.txt", creator)
	insertTaskAttachmentReport(t, ctx, directID)
	insertTaskAttachmentRef(t, ctx, directID, "report_synced", directID, directSyncedFile)
	assertTaskAttachmentReadable(t, ctx, rootID, creator, directSyncedFile, true)

	grandSyncedFile := insertOwnedTaskFile(t, ctx, "孙同步引用.txt", creator)
	insertTaskAttachmentReport(t, ctx, grandID)
	insertTaskAttachmentRef(t, ctx, grandID, "report_synced", grandID, grandSyncedFile)
	assertTaskAttachmentReadable(t, ctx, rootID, creator, grandSyncedFile, false)

	directDraftFile := insertOwnedTaskFile(t, ctx, "子草稿引用.txt", creator)
	insertTaskAttachmentRef(t, ctx, directID, "report_draft", directID, directDraftFile)
	assertTaskAttachmentReadable(t, ctx, rootID, creator, directDraftFile, false)

	templateFile := insertOwnedTaskFile(t, ctx, "模板引用.txt", creator)
	insertTaskAttachmentRef(t, ctx, rootID, "report_template", rootID, templateFile)
	assertTaskAttachmentReadable(t, ctx, rootID, creator, templateFile, false)
}

func TestGetTaskAttachmentURLRequiresAttachmentRef(t *testing.T) {
	ctx := taskTestContext(t)
	client, err := storage.Get()
	if err != nil {
		t.Skip("未配置 MinIO,跳过附件地址测试")
	}
	creator := insertTaskUser(t, ctx, "附件地址创建者")
	taskID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, taskID, "附件地址任务", "", creator, creator, "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, taskID)

	fileID := insertTaskFile(t, ctx, "附件地址.txt", 1)
	if _, err = dao.SysFile.Ctx(ctx).Data(do.SysFile{Bucket: client.Config().BucketPrivate}).
		Where(dao.SysFile.Columns().Id, fileID).Update(); err != nil {
		t.Fatalf("设置文件桶: %v", err)
	}

	if _, err = tasksvc.GetTaskAttachmentURL(ctx, creator, taskID, fileID, false); err == nil ||
		gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("没有引用行时附件地址应 404: %v", err)
	}

	insertTaskAttachmentRef(t, ctx, taskID, "task", taskID, fileID)
	result, err := tasksvc.GetTaskAttachmentURL(ctx, creator, taskID, fileID, false)
	if err != nil {
		t.Fatalf("插入任务引用后附件地址应成功: %v", err)
	}
	if result.URL == "" || result.OriginName != "附件地址.txt" {
		t.Fatalf("附件地址结果不正确: %+v", result)
	}
}
