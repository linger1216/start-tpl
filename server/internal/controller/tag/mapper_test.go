package tag

import (
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/model/entity"
)

func TestTagMapper(t *testing.T) {
	value, desc := "v", "说明"
	item, err := toItem(entity.SysTag{
		Id: "t1", Label: "标签", Value: value, Desc: desc, Sort: 2, Status: 1,
		CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	})
	if err != nil || item.Label != "标签" || item.Value == nil || *item.Value != value || item.Desc == nil || item.Sort != 2 {
		t.Fatalf("标签映射不正确: %+v %v", item, err)
	}
}

// 标签响应映射在父节点与可选字段为空时返回 nil 指针
func TestTagToItemHandlesNullables(t *testing.T) {
	item, err := toItem(entity.SysTag{Id: "t2", Label: "维度", Status: 0})
	if err != nil {
		t.Fatalf("toItem: %v", err)
	}
	if item.Id != "t2" || item.Status != 0 || item.Label != "维度" || item.Sort != 0 {
		t.Fatalf("基础字段映射不正确: %+v", item)
	}
	if item.ParentId != nil || item.Value != nil || item.Desc != nil {
		t.Fatalf("空字段应返回 nil 指针: %+v", item)
	}
	parent, value, desc := "p1", "v", "d"
	withFields, err := toItem(entity.SysTag{Id: "t3", ParentId: parent, Label: "子", Value: value, Desc: desc, Sort: 5})
	if err != nil || withFields.ParentId == nil || *withFields.ParentId != parent || withFields.Value == nil || *withFields.Value != value || withFields.Desc == nil || *withFields.Desc != desc {
		t.Fatalf("可选字段映射不正确: %+v %v", withFields, err)
	}
}
