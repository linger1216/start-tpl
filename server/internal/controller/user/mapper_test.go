package user

import (
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/model/entity"
	usersvc "stacktpl/server/internal/service/user"
)

func TestUserMapper(t *testing.T) {
	row := usersvc.Row{
		User: entity.SysUser{
			Id: "u1", Name: "用户", Email: "u@example.com", Phone: "13800000000",
			EmailVerified: 1, Image: "https://img", Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
		},
		DepartmentIDs: []string{"d1"}, DepartmentNames: []string{"部门"},
		RoleIDs: []string{"r1"}, RoleNames: []string{"角色"},
	}
	item, err := toItem(row)
	if err != nil {
		t.Fatalf("toItem: %v", err)
	}
	if item.Id != "u1" || item.Name != "用户" || item.Email != "u@example.com" ||
		item.Phone == nil || *item.Phone != "13800000000" || !item.EmailVerified ||
		len(item.DepartmentIds) != 1 || len(item.RoleIds) != 1 {
		t.Fatalf("用户映射不正确: %+v", item)
	}
}
