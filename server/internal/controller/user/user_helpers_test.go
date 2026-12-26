package user

import (
	"encoding/json"
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/model/entity"
	usersvc "stacktpl/server/internal/service/user"
)

// 审计快照应把用户资料与角色部门拼成稳定 JSON，空行返回空串。
func TestUserSnapshotBuildsAuditJSON(t *testing.T) {
	if got := userSnapshot(nil); got != "" {
		t.Fatalf("空行快照应为空串，得到 %q", got)
	}
	locked := gtime.Now()
	row := &usersvc.Row{
		User: entity.SysUser{
			Id: "u1", Name: "张三", Email: "u@example.com", Phone: "13800000000",
			Image: "https://img/a.png", Status: 1, EmailVerified: 1,
		},
		DepartmentIDs: []string{"d1"}, DepartmentNames: []string{"研发"},
		RoleIDs: []string{"r1"}, RoleNames: []string{"管理员"}, LockedUntil: locked,
	}
	raw := userSnapshot(row)
	var snapshot map[string]any
	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
		t.Fatalf("快照不是合法 JSON: %v，原文=%s", err, raw)
	}
	if snapshot["name"] != "张三" || snapshot["email"] != "u@example.com" || snapshot["phone"] != "13800000000" ||
		snapshot["image"] != "https://img/a.png" || snapshot["status"] != float64(1) || snapshot["emailVerified"] != float64(1) {
		t.Fatalf("快照用户字段不正确: %v", snapshot)
	}
	roleIDs, _ := snapshot["roleIds"].([]any)
	deptIDs, _ := snapshot["departmentIds"].([]any)
	roleNames, _ := snapshot["roleNames"].([]any)
	deptNames, _ := snapshot["departmentNames"].([]any)
	if len(roleIDs) != 1 || len(deptIDs) != 1 || len(roleNames) != 1 || len(deptNames) != 1 {
		t.Fatalf("快照关联字段不正确: %v", snapshot)
	}
}

// 批量映射应返回非 nil 空切片，并按行输出完整用户项。
func TestToItemsMapsRowsAndEmptyList(t *testing.T) {
	empty, err := toItems(nil)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("空列表应映射为非 nil 空切片: %v %v", empty, err)
	}
	rows := []usersvc.Row{
		{
			User:          entity.SysUser{Id: "u1", Name: "甲", Email: "a@example.com", Status: 1, EmailVerified: 1},
			DepartmentIDs: []string{"d1"}, DepartmentNames: []string{"部门"},
			RoleIDs: []string{"r1"}, RoleNames: []string{"角色"},
		},
		{
			User: entity.SysUser{Id: "u2", Name: "乙", Email: "b@example.com", Status: 0},
		},
	}
	items, err := toItems(rows)
	if err != nil || len(items) != 2 {
		t.Fatalf("批量映射不正确: %d %v", len(items), err)
	}
	if items[0].Id != "u1" || items[0].Name != "甲" || !items[0].EmailVerified ||
		len(items[0].DepartmentIds) != 1 || len(items[0].RoleIds) != 1 {
		t.Fatalf("第一行映射不正确: %+v", items[0])
	}
	if items[1].Id != "u2" || items[1].EmailVerified || items[1].Status != 0 {
		t.Fatalf("第二行映射不正确: %+v", items[1])
	}
}

// 用户项映射应把空电话与空头像转为 nil，并保留锁定到期时间。
func TestToItemMapsOptionalFields(t *testing.T) {
	locked := gtime.Now()
	row := usersvc.Row{
		User: entity.SysUser{
			Id: "u1", Name: "张三", Email: "u@example.com", Phone: "", Image: "",
			Status: 0, EmailVerified: 0, CreatedBy: "actor", UpdatedBy: "editor",
			CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
		},
		LockedUntil: locked,
	}
	item, err := toItem(row)
	if err != nil {
		t.Fatalf("toItem: %v", err)
	}
	if item.Id != "u1" || item.Status != 0 || item.EmailVerified || item.Phone != nil || item.Image != nil {
		t.Fatalf("可选字段映射不正确: %+v", item)
	}
	if item.CreatedBy == nil || *item.CreatedBy != "actor" || item.UpdatedBy == nil || *item.UpdatedBy != "editor" ||
		item.LockedUntil == nil || *item.LockedUntil == "" {
		t.Fatalf("公共字段或锁定时间映射不正确: %+v", item)
	}
}
