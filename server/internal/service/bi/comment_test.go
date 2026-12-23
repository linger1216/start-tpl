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
		{ID: "r1", TargetType: "SHEET", TargetID: "s1", UserID: "u1", Content: "先根", MentionsJSON: `["u9"]`, CreatedAt: early, Status: 1},
		{ID: "p2", ParentID: "r1", TargetType: "SHEET", TargetID: "s1", UserID: "u3", Content: "后回复", CreatedAt: replyLate, Status: 1},
		{ID: "p1", ParentID: "r1", TargetType: "SHEET", TargetID: "s1", UserID: "u2", Content: "先回复", MentionsJSON: `["u1","u9"]`, CreatedAt: replyEarly, Status: 1},
		{ID: "orphan", ParentID: "missing", TargetType: "SHEET", TargetID: "s1", UserID: "u4", Content: "孤儿", CreatedAt: early, Status: 1},
	}
	users := map[string]UserBrief{
		"u1": {ID: "u1", Name: "张三", Email: "u1@example.com"},
		"u2": {ID: "u2", Name: "李四", Email: "u2@example.com"},
		"u9": {ID: "u9", Name: "被提及", Email: "u9@example.com"},
	}
	roots := assembleCommentTree(rows, users)
	if len(roots) != 2 {
		t.Fatalf("应有 2 个根评论: %+v", roots)
	}
	if roots[0].ID != "r1" || roots[1].ID != "r2" {
		t.Fatalf("根评论应按 createdAt 升序: %s, %s", roots[0].ID, roots[1].ID)
	}
	if roots[0].User.Name != "张三" {
		t.Fatalf("根评论用户信息不符: %+v", roots[0].User)
	}
	if len(roots[0].Mentions) != 1 || roots[0].Mentions[0].User.Name != "被提及" ||
		roots[0].Mentions[0].ID != "r1:u9" || roots[0].Mentions[0].UserID != "u9" {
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
	if len(roots[0].Replies[0].Mentions) != 2 ||
		roots[0].Replies[0].Mentions[0].UserID != "u1" || roots[0].Replies[0].Mentions[1].UserID != "u9" {
		t.Fatalf("回复提及顺序/数量不符: %+v", roots[0].Replies[0].Mentions)
	}
	if len(roots[1].Replies) != 0 || roots[1].Replies == nil {
		t.Fatalf("无回复时 replies 应为空数组而非 nil: %+v", roots[1].Replies)
	}
	if roots[0].Replies[0].User.Name == "未知" {
		t.Fatal("已知用户不应显示为未知")
	}
	missing := assembleCommentTree([]commentRow{{ID: "x", UserID: "missing", Content: "x"}}, nil)
	if len(missing) != 1 || missing[0].User.Name != "未知" {
		t.Fatalf("未知用户应回退: %+v", missing)
	}
	if missing[0].Mentions == nil || len(missing[0].Mentions) != 0 {
		t.Fatalf("无提及时 mentions 应为空数组而非 nil: %+v", missing[0].Mentions)
	}
}

func TestDecodeAndEncodeCommentMentionIDs(t *testing.T) {
	cases := map[string][]string{
		"":                      {},
		"   ":                   {},
		"null":                  {},
		"[]":                    {},
		`not-json`:              {},
		`{"userId":"u1"}`:       {},
		`["u1","u2"]`:           {"u1", "u2"},
		`[" u1 ","u1","","u2"]`: {"u1", "u2"},
		`[null]`:                {},
	}
	for raw, want := range cases {
		got := decodeCommentMentionIDs(raw)
		if len(got) != len(want) {
			t.Fatalf("解析 %q 期望 %v,实际 %v", raw, want, got)
		}
		for index := range want {
			if got[index] != want[index] {
				t.Fatalf("解析 %q 期望 %v,实际 %v", raw, want, got)
			}
		}
	}

	empty, err := encodeCommentMentionIDs(nil)
	if err != nil || empty != nil {
		t.Fatalf("无提及应写 NULL: value=%v err=%v", empty, err)
	}
	encoded, err := encodeCommentMentionIDs([]string{"u1", "u2"})
	if err != nil || encoded != `["u1","u2"]` {
		t.Fatalf("提及编码不符: value=%v err=%v", encoded, err)
	}
}
