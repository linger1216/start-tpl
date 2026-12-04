package role

import (
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/model/entity"
)

func TestRoleMapper(t *testing.T) {
	remark := "备注"
	item, err := toItem(entity.SysRole{
		Id: "r1", Name: "角色", Sort: 2, Remark: remark, Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}, 3)
	if err != nil || item.Name != "角色" || item.Sort != 2 || item.MemberCount != 3 || item.Remark == nil || *item.Remark != remark {
		t.Fatalf("角色映射不正确: %+v %v", item, err)
	}
}
