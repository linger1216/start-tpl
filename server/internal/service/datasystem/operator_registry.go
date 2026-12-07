package datasystem

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// 数据算子是写在 Go 代码里的规则:输入槽 → 输出槽。
// 新增算子只需在 buildOperators 里加一条,不用改 API、校验或前端分支。
// 每个算子自带的参数直接固化在 Run 闭包里。

// dateTimeLayout 是「日期」类型与日期标准化算子共用的唯一格式。
const dateTimeLayout = "2006-01-02 15:04:05"

// dateInputLayouts 是日期标准化允许的输入写法;输出一律是 dateTimeLayout。
var dateInputLayouts = []string{dateTimeLayout, "2006-01-02 15:04", time.DateOnly, time.RFC3339}

// operatorList 是全部内置算子,按 ID 排序后只读使用。
var operatorList = buildOperators()

func buildOperators() []OperatorDef {
	defs := []OperatorDef{
		{
			ID:      "trim",
			Name:    "去首尾空格",
			Summary: "去掉文本首尾的空白,用于编码、姓名这类不该带空格的字段。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "文本"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "结果"}},
			Samples: []map[string]string{{"value": " 张三 "}},
			Run: func(inputs map[string]string) (map[string]string, error) {
				return map[string]string{"value": strings.TrimSpace(inputs["value"])}, nil
			},
		},
		{
			ID:      "split_contact",
			Name:    "联系人拆分",
			Summary: "把「姓名（手机号）」拆成姓名和手机号两个字段。",
			Inputs:  []OperatorSlot{{Key: "value", Label: "联系人"}},
			Outputs: []OperatorSlot{{Key: "name", Label: "姓名"}, {Key: "phone", Label: "手机号"}},
			Samples: []map[string]string{
				{"value": "张三（19988232211）"},
				{"value": "李四(138 0013 8000)"},
				{"value": "缺少手机号"},
			},
			Run: func(inputs map[string]string) (map[string]string, error) {
				value := strings.TrimSpace(inputs["value"])
				if value == "" {
					return map[string]string{}, nil
				}
				match := contactPattern.FindStringSubmatch(value)
				if len(match) != 3 || strings.TrimSpace(match[1]) == "" {
					return nil, fmt.Errorf("应使用「姓名（手机号）」格式")
				}
				return map[string]string{
					"name":  strings.TrimSpace(match[1]),
					"phone": strings.NewReplacer(" ", "", "-", "").Replace(match[2]),
				}, nil
			},
		},
		{
			ID:      "normalize_date",
			Name:    "日期标准化",
			Summary: "把日期统一成 YYYY-MM-DD HH:MM:SS;只有日期没有时间的按 00:00:00 补齐。",
			Params:  "日期格式：YYYY-MM-DD HH:MM:SS",
			Type:    "date",
			Inputs:  []OperatorSlot{{Key: "value", Label: "日期"}},
			Outputs: []OperatorSlot{{Key: "value", Label: "日期"}},
			Samples: []map[string]string{
				{"value": "2026-12-05 13:04:05"},
				{"value": "2026-12-05"},
				{"value": "不是日期"},
			},
			Run: func(inputs map[string]string) (map[string]string, error) {
				value := strings.TrimSpace(inputs["value"])
				if value == "" {
					return map[string]string{}, nil
				}
				normalized, err := normalizeDate(value)
				if err != nil {
					return nil, err
				}
				return map[string]string{"value": normalized}, nil
			},
		},
	}
	sort.Slice(defs, func(i, j int) bool { return defs[i].ID < defs[j].ID })
	return defs
}

// ListOperators 返回匹配关键字的算子目录,按 ID 排序。
func ListOperators(keyword string) []OperatorDef {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	results := make([]OperatorDef, 0, len(operatorList))
	for _, def := range operatorList {
		if keyword != "" && !strings.Contains(strings.ToLower(def.ID+" "+def.Name+" "+def.Summary+" "+def.Params), keyword) {
			continue
		}
		results = append(results, def)
	}
	return results
}

// FindOperator 按稳定 ID 查注册表。
func FindOperator(id string) (OperatorDef, bool) {
	for _, def := range operatorList {
		if def.ID == id {
			return def, true
		}
	}
	return OperatorDef{}, false
}

// normalizeDate 把日期文本统一成 dateTimeLayout;只给日期时补 00:00:00。
func normalizeDate(value string) (string, error) {
	for _, layout := range dateInputLayouts {
		date, err := time.ParseInLocation(layout, value, time.Local)
		if err == nil && date.Year() > 0 {
			return date.Format(dateTimeLayout), nil
		}
	}
	return "", fmt.Errorf("日期与格式 YYYY-MM-DD HH:MM:SS 不符")
}
