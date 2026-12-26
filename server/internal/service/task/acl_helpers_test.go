package task

import (
	"context"
	"testing"
)

// TestWhoMatchesRecognizesRoles 验证转移边 who 角色集合对创建人、执行人与参与者身份的匹配。
func TestWhoMatchesRecognizesRoles(t *testing.T) {
	cases := []struct {
		name          string
		who           []string
		creatorID     string
		executorID    string
		userID        string
		isParticipant bool
		want          bool
	}{
		{"创建人命中", []string{"creator"}, "u1", "u2", "u1", false, true},
		{"执行人命中", []string{"executor"}, "u1", "u2", "u2", false, true},
		{"参与者命中", []string{"participant"}, "u1", "u2", "u3", true, true},
		{"参与者未命中", []string{"participant"}, "u1", "u2", "u3", false, false},
		{"空角色无人可走", []string{}, "u1", "u2", "u1", true, false},
		{"未知角色被忽略", []string{"admin"}, "u1", "u2", "u1", true, false},
		{"角色不匹配", []string{"creator"}, "u1", "u2", "u3", true, false},
		{"多角色任意命中", []string{"executor", "participant"}, "u1", "u2", "u3", true, true},
	}
	for _, item := range cases {
		if got := whoMatches(item.who, item.creatorID, item.executorID, item.userID, item.isParticipant); got != item.want {
			t.Fatalf("%s: whoMatches = %v, want %v", item.name, got, item.want)
		}
	}
}

// TestCanReadAllowsAdminAndTaskParticipants 验证管理员、创建人、执行人与成员可直接读取任务。
func TestCanReadAllowsAdminAndTaskParticipants(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name     string
		userID   string
		isAdmin  bool
		isMember bool
		want     bool
	}{
		{"管理员旁路", "admin", true, false, true},
		{"创建人", "u1", false, false, true},
		{"执行人", "u2", false, false, true},
		{"参与者成员", "u3", false, true, true},
	}
	for _, item := range cases {
		allowed, err := CanRead(ctx, "task-1", "u1", "u2", item.userID, item.isAdmin, item.isMember)
		if err != nil || allowed != item.want {
			t.Fatalf("%s: CanRead = %v, %v; want %v", item.name, allowed, err, item.want)
		}
	}
}
