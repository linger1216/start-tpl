package menu

import (
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/model/entity"
)

func TestMenuMapper(t *testing.T) {
	parent := "p1"
	icon, perm := "settings", "sys:test:view"
	item, err := toItem(entity.SysMenu{
		Id: "m1", ParentId: parent, Name: "菜单", Path: "/x", Icon: icon, Sort: 2,
		Visible: 1, Type: 1, Perm: perm, Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	})
	if err != nil || item.Name != "菜单" || item.Path != "/x" || item.Icon == nil ||
		item.Visible != 1 || item.Type != 1 || item.Perm == nil {
		t.Fatalf("菜单映射不正确: %+v %v", item, err)
	}
}
