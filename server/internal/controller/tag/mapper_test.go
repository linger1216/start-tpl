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
