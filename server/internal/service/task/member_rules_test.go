package task

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

// TestNormalizeCreateMembersDeduplicatesExecutors 验证创建任务成员时创建人忽略、执行人去重并与参与者分离。
func TestNormalizeCreateMembersDeduplicatesExecutors(t *testing.T) {
	executors, participants, err := normalizeCreateMembers([]MemberInput{
		{UserId: "creator", Role: "participant"},
		{UserId: " exec1 ", Role: "executor"},
		{UserId: "exec2", Role: "executor"},
		{UserId: "m1", Role: "participant"},
	}, " exec1 ", "creator")
	if err != nil {
		t.Fatalf("合法成员入参不应报错: %v", err)
	}
	if len(executors) != 2 || executors[0] != "exec1" || executors[1] != "exec2" {
		t.Fatalf("执行人列表不正确: %#v", executors)
	}
	if len(participants) != 1 || participants[0] != "m1" {
		t.Fatalf("参与者列表不正确: %#v", participants)
	}
}

// TestNormalizeCreateMembersRejectsConflicts 验证空成员、非法角色、重复成员与执行人兼参与者冲突均报 400。
func TestNormalizeCreateMembersRejectsConflicts(t *testing.T) {
	cases := []struct {
		name          string
		members       []MemberInput
		executorField string
		creatorID     string
		want          string
	}{
		{"成员为空", []MemberInput{{UserId: " ", Role: "participant"}}, "", "creator", "任务成员不能为空"},
		{"角色非法", []MemberInput{{UserId: "u1", Role: "admin"}}, "", "creator", "任务成员角色无效"},
		{"成员重复", []MemberInput{{UserId: "u1", Role: "participant"}, {UserId: " u1 ", Role: "participant"}}, "", "creator", "任务成员不能重复"},
		{"执行人与参与者冲突", []MemberInput{{UserId: "u1", Role: "participant"}}, "u1", "creator", "执行人不能同时作为参与者"},
	}
	for _, item := range cases {
		_, _, err := normalizeCreateMembers(item.members, item.executorField, item.creatorID)
		if err == nil || !strings.Contains(err.Error(), item.want) {
			t.Fatalf("%s: 错误 = %v, 期望包含 %q", item.name, err, item.want)
		}
		if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("%s: 错误码应为 40000: %v", item.name, gerror.Code(err).Code())
		}
	}
}
