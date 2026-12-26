package para

import (
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/model/entity"
	parasvc "stacktpl/server/internal/service/para"
)

// 参数响应映射会转换公共字段、分组说明指针与可编辑标记
func TestParaToItemMapsFields(t *testing.T) {
	now := gtime.Now()
	row := parasvc.Row{
		SysPara: entity.SysPara{
			Id: "p1", ParaKey: "app.enabled", ParaValue: "true", ParaType: parasvc.TypeEnum,
			ParaGroup: " 分组 ", Remark: " 说明 ", Status: 1, Editable: 1,
			CreatedBy: "u1", UpdatedBy: "u2", CreatedAt: now, UpdatedAt: now,
		},
		Options: &parasvc.Options{Source: "custom", Values: []parasvc.Option{{Label: "开", Value: "true"}}},
	}
	item, err := toItem(row)
	if err != nil {
		t.Fatalf("toItem: %v", err)
	}
	if item.Id != "p1" || item.Status != 1 || item.Key != "app.enabled" || item.Value != "true" || item.Type != parasvc.TypeEnum {
		t.Fatalf("基础字段映射不正确: %+v", item)
	}
	if item.Group == nil || *item.Group != " 分组 " || item.Remark == nil || *item.Remark != " 说明 " {
		t.Fatalf("分组/说明应返回指针并原样透传: %+v", item)
	}
	if !item.Editable {
		t.Fatal("Editable=1 应映射为 true")
	}
	if item.Options == nil || item.Options.Source != "custom" || len(item.Options.Values) != 1 || item.Options.Values[0].Label != "开" {
		t.Fatalf("枚举配置映射不正确: %+v", item.Options)
	}
	isEditable, err := toItem(parasvc.Row{SysPara: entity.SysPara{Id: "p2", ParaKey: "k", Editable: 0}})
	if err != nil || isEditable.Editable || isEditable.Group != nil || isEditable.Options != nil {
		t.Fatalf("空字段与不可编辑映射不正确: %+v %v", isEditable, err)
	}
}

// 参数枚举配置转换对空输入返回 nil，空取值列表归一成空切片
func TestParaOptionsConversionPreservesEmptyValues(t *testing.T) {
	if converted, err := toOptions(nil); err != nil || converted != nil {
		t.Fatalf("nil 应保持 nil: %+v %v", converted, err)
	}
	if converted, err := fromOptions(nil); err != nil || converted != nil {
		t.Fatalf("nil 应保持 nil: %+v %v", converted, err)
	}
	converted, err := toOptions(&parasvc.Options{Source: "custom"})
	if err != nil || converted == nil || converted.Values == nil || len(converted.Values) != 0 {
		t.Fatalf("空枚举取值应返回空切片: %+v %v", converted, err)
	}
	from, err := fromOptions(&v1.ParaOptions{Source: "dict", Code: "common_bool"})
	if err != nil || from == nil || from.Source != "dict" || from.Code != "common_bool" || from.Values == nil {
		t.Fatalf("to service 转换不正确: %+v %v", from, err)
	}
	values, err := fromOptions(&v1.ParaOptions{Source: "custom", Values: []v1.ParaOption{{Label: "开", Value: "true"}}})
	if err != nil || values == nil || len(values.Values) != 1 || values.Values[0].Value != "true" {
		t.Fatalf("枚举取值转换不正确: %+v %v", values, err)
	}
}
