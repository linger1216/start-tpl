package dict

import (
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/model/entity"
	dictsvc "stacktpl/server/internal/service/dict"
)

func TestDictMapper(t *testing.T) {
	item, err := toItem(dictsvc.Row{
		SysDict: entity.SysDict{Id: "d1", Code: "code", Name: "字典", Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now()},
		Items:   []dictsvc.Item{{Label: "A", Value: "a"}},
	})
	if err != nil || item.Code != "code" || item.Name != "字典" || len(item.Items) != 1 || item.Items[0].Value != "a" {
		t.Fatalf("字典映射不正确: %+v %v", item, err)
	}
}

// 字典项转换保持顺序并在空输入时返回空切片
func TestDictToItemsMapsFields(t *testing.T) {
	empty, err := toItems(nil)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("空输入应返回空切片: %#v %v", empty, err)
	}
	items, err := toItems([]v1.DictValueItem{{Label: "甲", Value: "a"}, {Label: "乙", Value: "b"}})
	if err != nil || len(items) != 2 {
		t.Fatalf("转换字典项: %+v %v", items, err)
	}
	if items[0].Label != "甲" || items[0].Value != "a" || items[1].Value != "b" {
		t.Fatalf("字典项字段不正确: %+v", items)
	}
}
