package task_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	tasksvc "stacktpl/server/internal/service/task"
)

func TestCommentMentionAttachmentAndRemove(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "评论创建者")
	member := insertTaskUser(t, ctx, "评论作者")
	outsider := insertTaskUser(t, ctx, "评论局外人")
	taskID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, taskID, "评论任务", "", creator, "", "open", payload, nil, nil)
	insertTaskMember(t, ctx, taskID, member)
	cleanupTaskRows(t, ctx, taskID)
	fileID := insertOwnedTaskFile(t, ctx, "评论附件.txt", member)
	outsiderFileID := insertOwnedTaskFile(t, ctx, "他人评论附件.txt", outsider)

	if _, err := tasksvc.CreateComment(ctx, outsider, "评论局外人", taskID, tasksvc.CreateCommentInput{
		Content: "越权评论",
	}); err == nil || gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非相关方评论应 403: %v", err)
	}
	if _, err := tasksvc.CreateComment(ctx, member, "评论作者", taskID, tasksvc.CreateCommentInput{
		Content: "使用他人附件", Attachments: []string{outsiderFileID},
	}); err == nil || gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("使用他人附件应 403: %v", err)
	}
	if _, err := tasksvc.CreateComment(ctx, member, "评论作者", taskID, tasksvc.CreateCommentInput{
		Content: "提及局外人", MentionIds: []string{outsider},
	}); !taskBadRequest(err) {
		t.Fatalf("提及非成员应 400: %v", err)
	}

	result, err := tasksvc.CreateComment(ctx, member, "评论作者", taskID, tasksvc.CreateCommentInput{
		Content: "  评论正文 @创建者  ", Attachments: []string{fileID},
		MentionIds: []string{creator, member},
	})
	if err != nil {
		t.Fatalf("创建评论: %v", err)
	}
	if len(result.MentionIds) != 1 || result.MentionIds[0] != creator {
		t.Fatalf("@ 提及应只保留创建者: %+v", result.MentionIds)
	}
	commentCols := dao.TcComment.Columns()
	record, err := dao.TcComment.Ctx(ctx).Where(commentCols.Id, result.Id).One()
	if err != nil || record.IsEmpty() {
		t.Fatalf("读取评论: %v", err)
	}
	if record[commentCols.Content].String() != "评论正文 @创建者" ||
		record[commentCols.AuthorId].String() != member {
		t.Fatalf("评论内容不正确: %+v", record)
	}
	var storedAttachments []string
	if err = json.Unmarshal([]byte(record[commentCols.Attachments].String()), &storedAttachments); err != nil ||
		len(storedAttachments) != 1 || storedAttachments[0] != fileID {
		t.Fatalf("评论附件不正确: %v %+v", err, storedAttachments)
	}
	refCols := dao.TcAttachmentRef.Columns()
	refCount, err := dao.TcAttachmentRef.Ctx(ctx).
		Where(refCols.SourceType, "comment").
		Where(refCols.SourceId, result.Id).
		WhereNull(refCols.DeletedAt).
		Count()
	if err != nil || refCount != 1 {
		t.Fatalf("评论附件引用应 1 条: %d %v", refCount, err)
	}
	logRecord, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, "comment.create").
		One()
	if err != nil || logRecord.IsEmpty() {
		t.Fatalf("读取评论日志: %v", err)
	}
	var logDetail struct {
		Attachments int      `json:"attachments"`
		MentionIds  []string `json:"mentionIds"`
	}
	if err = json.Unmarshal([]byte(logRecord[dao.TcLog.Columns().Detail].String()), &logDetail); err != nil {
		t.Fatalf("解析评论日志: %v", err)
	}
	if logDetail.Attachments != 1 || len(logDetail.MentionIds) != 1 || logDetail.MentionIds[0] != creator {
		t.Fatalf("评论日志不正确: %+v", logDetail)
	}

	if _, err = tasksvc.ListComments(ctx, outsider, taskID, tasksvc.CommentFilter{}); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非相关方读取评论应 403: %v", err)
	}
	list, err := tasksvc.ListComments(ctx, creator, taskID, tasksvc.CommentFilter{})
	if err != nil || list.Total != 1 || len(list.Items) != 1 {
		t.Fatalf("评论列表不正确: %+v %v", list, err)
	}
	if len(list.Items[0].Attachments) != 1 || list.Items[0].Attachments[0].Id != fileID {
		t.Fatalf("评论列表附件不正确: %+v", list.Items[0].Attachments)
	}

	if err = tasksvc.RemoveComment(ctx, creator, "评论创建者", taskID, result.Id); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非作者删除评论应 403: %v", err)
	}
	if err = tasksvc.RemoveComment(ctx, member, "评论作者", taskID, result.Id); err != nil {
		t.Fatalf("删除评论: %v", err)
	}
	deleted, err := dao.TcComment.Ctx(ctx).Unscoped().Where(commentCols.Id, result.Id).One()
	if err != nil || deleted.IsEmpty() {
		t.Fatalf("软删后评论行应保留: %v", err)
	}
	if deleted[commentCols.DeletedAt] == nil || deleted[commentCols.DeletedAt].IsNil() {
		t.Fatalf("评论应软删: %+v", deleted)
	}
	list, err = tasksvc.ListComments(ctx, creator, taskID, tasksvc.CommentFilter{})
	if err != nil || list.Total != 0 {
		t.Fatalf("软删评论不应出现在列表: %+v %v", list, err)
	}
	logCount, err := dao.TcLog.Ctx(ctx).
		Where(dao.TcLog.Columns().TaskId, taskID).
		Where(dao.TcLog.Columns().Event, "comment.remove").
		Count()
	if err != nil || logCount != 1 {
		t.Fatalf("删除评论日志应 1 条: %d %v", logCount, err)
	}

	refCols = dao.TcAttachmentRef.Columns()
	activeRefs, err := dao.TcAttachmentRef.Ctx(ctx).
		Where(refCols.SourceType, "comment").
		Where(refCols.SourceId, result.Id).
		WhereNull(refCols.DeletedAt).
		Count()
	if err != nil || activeRefs != 0 {
		t.Fatalf("删除评论后附件引用应在同一事务内软删: %d %v", activeRefs, err)
	}
	deletedRef, err := dao.TcAttachmentRef.Ctx(ctx).Unscoped().
		Where(refCols.SourceType, "comment").
		Where(refCols.SourceId, result.Id).
		One()
	if err != nil || deletedRef.IsEmpty() || deletedRef[refCols.DeletedAt].IsNil() {
		t.Fatalf("评论附件引用应保留软删行: %+v %v", deletedRef, err)
	}
	readable, err := tasksvc.CanReadTaskAttachment(ctx, taskID, creator, fileID)
	if err != nil {
		t.Fatalf("删除评论后附件鉴权出错: %v", err)
	}
	if readable {
		t.Fatal("删除评论后附件读路径不应再放行")
	}
	if _, err = tasksvc.GetTaskAttachmentURL(ctx, creator, taskID, fileID, false); err == nil ||
		gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("删除评论后附件地址应 404: %v", err)
	}
}

func TestCommentPaginationAndTaskLogs(t *testing.T) {
	ctx := taskTestContext(t)
	creator := insertTaskUser(t, ctx, "评论分页创建者")
	taskID := ids.New()
	payload := marshalTaskPayload(t, map[string]any{"workflow": workflowPayload()})
	insertTaskRow(t, ctx, taskID, "评论分页任务", "", creator, "", "open", payload, nil, nil)
	cleanupTaskRows(t, ctx, taskID)

	base := time.Now().Add(-time.Hour)
	commentIDs := make([]string, 0, 3)
	for index := 0; index < 3; index++ {
		commentID := ids.New()
		commentIDs = append(commentIDs, commentID)
		at := gtime.New(base.Add(time.Duration(index) * time.Second))
		if _, err := dao.TcComment.Ctx(ctx).Data(do.TcComment{
			Id: commentID, TaskId: taskID, AuthorId: creator, Content: "评论内容",
			Status: 1, CreatedAt: at, UpdatedAt: at,
		}).Insert(); err != nil {
			t.Fatalf("创建分页评论: %v", err)
		}
	}
	firstPage, err := tasksvc.ListComments(ctx, creator, taskID, tasksvc.CommentFilter{Page: 1, PageSize: 2})
	if err != nil || firstPage.Total != 3 || len(firstPage.Items) != 2 ||
		firstPage.Items[0].Id != commentIDs[0] || firstPage.Items[1].Id != commentIDs[1] {
		t.Fatalf("评论第一页不正确: %+v %v", firstPage, err)
	}
	secondPage, err := tasksvc.ListComments(ctx, creator, taskID, tasksvc.CommentFilter{Page: 2, PageSize: 2})
	if err != nil || secondPage.Total != 3 || len(secondPage.Items) != 1 ||
		secondPage.Items[0].Id != commentIDs[2] {
		t.Fatalf("评论第二页不正确: %+v %v", secondPage, err)
	}

	logIDs := make([]string, 0, 3)
	for index := 0; index < 3; index++ {
		logID := ids.New()
		logIDs = append(logIDs, logID)
		at := gtime.New(base.Add(time.Duration(index) * time.Second))
		if _, err = dao.TcLog.Ctx(ctx).Data(do.TcLog{
			Id: logID, TaskId: taskID, Event: "task.update", ActorId: creator,
			ActorName: "评论分页创建者", Detail: `{"index":0}`, Status: 1, CreatedAt: at,
		}).Insert(); err != nil {
			t.Fatalf("创建分页日志: %v", err)
		}
	}
	logs, err := tasksvc.ListTaskLogs(ctx, creator, taskID, tasksvc.LogFilter{Page: 1, PageSize: 2})
	if err != nil || logs.Total != 3 || len(logs.Items) != 2 {
		t.Fatalf("日志第一页不正确: %+v %v", logs, err)
	}
	if logs.Items[0].Id != logIDs[2] || logs.Items[1].Id != logIDs[1] {
		t.Fatalf("日志应按时间倒序: %+v", logs.Items)
	}
	if logs.Items[0].ActorName == nil || *logs.Items[0].ActorName != "评论分页创建者" {
		t.Fatalf("日志操作人姓名不正确: %+v", logs.Items[0].ActorName)
	}
	secondLogPage, err := tasksvc.ListTaskLogs(ctx, creator, taskID, tasksvc.LogFilter{Page: 2, PageSize: 2})
	if err != nil || len(secondLogPage.Items) != 1 || secondLogPage.Items[0].Id != logIDs[0] {
		t.Fatalf("日志第二页不正确: %+v %v", secondLogPage, err)
	}
	if !strings.Contains(string(secondLogPage.Items[0].Detail), "index") {
		t.Fatalf("日志 detail 应原样返回: %s", secondLogPage.Items[0].Detail)
	}
}
