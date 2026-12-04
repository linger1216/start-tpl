package dict

import (
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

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
