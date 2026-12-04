package department

import (
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/model/entity"
)

func TestDepartmentMapper(t *testing.T) {
	parent := "p1"
	remark := "备注"
	item, err := toItem(entity.SysDept{
		Id: "d1", ParentId: parent, Name: "部门", Sort: 2, Remark: remark, Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	})
	if err != nil || item.Name != "部门" || item.ParentId == nil || *item.ParentId != parent || item.Remark == nil {
		t.Fatalf("部门映射不正确: %+v %v", item, err)
	}
}
