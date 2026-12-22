package bi

import (
	"testing"

	"github.com/gogf/gf/v2/os/gtime"
)

func TestAssembleCommentTree(t *testing.T) {
	early := gtime.New("2026-01-01 10:00:00")
	late := gtime.New("2026-01-01 11:00:00")
	replyEarly := gtime.New("2026-01-01 10:05:00")
	replyLate := gtime.New("2026-01-01 10:10:00")
	rows := []commentRow{
		{ID: "r2", TargetType: "SHEET", TargetID: "s1", UserID: "u2", Content: "后根", CreatedAt: late, Status: 1},
		{ID: "r1", TargetType: "SHEET", TargetID: "s1", UserID: "u1", Content: "先根", CreatedAt: early, Status: 1},
		{ID: "p2", ParentID: "r1", TargetType: "SHEET", TargetID: "s1", UserID: "u3", Content: "后回复", CreatedAt: replyLate, Status: 1},
		{ID: "p1", ParentID: "r1", TargetType: "SHEET", TargetID: "s1", UserID: "u2", Content: "先回复", CreatedAt: replyEarly, Status: 1},
		{ID: "orphan", ParentID: "missing", TargetType: "SHEET", TargetID: "s1", UserID: "u4", Content: "孤儿", CreatedAt: early, Status: 1},
	}
	mentions := []commentMentionRow{
		{ID: "m1", CommentID: "r1", UserID: "u9"},
		{ID: "m2", CommentID: "p1", UserID: "u1"},
		{ID: "m3", CommentID: "p1", UserID: "u9"},
	}
	users := map[string]UserBrief{
		"u1": {ID: "u1", Name: "张三", Email: "u1@example.com"},
		"u2": {ID: "u2", Name: "李四", Email: "u2@example.com"},
		"u9": {ID: "u9", Name: "被提及", Email: "u9@example.com"},
	}
	roots := assembleCommentTree(rows, mentions, users)
	if len(roots) != 2 {
		t.Fatalf("应有 2 个根评论: %+v", roots)
	}
	if roots[0].ID != "r1" || roots[1].ID != "r2" {
		t.Fatalf("根评论应按 createdAt 升序: %s, %s", roots[0].ID, roots[1].ID)
	}
	if roots[0].User.Name != "张三" {
		t.Fatalf("根评论用户信息不符: %+v", roots[0].User)
	}
	if len(roots[0].Mentions) != 1 || roots[0].Mentions[0].User.Name != "被提及" {
		t.Fatalf("根评论提及不符: %+v", roots[0].Mentions)
	}
	if len(roots[0].Replies) != 2 {
		t.Fatalf("根评论应有 2 条回复: %+v", roots[0].Replies)
	}
	if roots[0].Replies[0].ID != "p1" || roots[0].Replies[1].ID != "p2" {
		t.Fatalf("回复应按 createdAt 升序: %+v", roots[0].Replies)
	}
	if roots[0].Replies[0].User.Name != "李四" {
		t.Fatalf("回复用户信息不符: %+v", roots[0].Replies[0].User)
	}
	if len(roots[0].Replies[0].Mentions) != 2 {
		t.Fatalf("回复提及数量不符: %+v", roots[0].Replies[0].Mentions)
	}
	if len(roots[1].Replies) != 0 || roots[1].Replies == nil {
		t.Fatalf("无回复时 replies 应为空数组而非 nil: %+v", roots[1].Replies)
	}
	if roots[0].Replies[0].User.Name == "未知" {
		t.Fatal("已知用户不应显示为未知")
	}
	missing := assembleCommentTree([]commentRow{{ID: "x", UserID: "missing", Content: "x"}}, nil, nil)
	if len(missing) != 1 || missing[0].User.Name != "未知" {
		t.Fatalf("未知用户应回退: %+v", missing)
	}
}
