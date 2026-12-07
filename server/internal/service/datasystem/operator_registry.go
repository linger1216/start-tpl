package datasystem

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// 数据算子是写在 Go 代码里的规则:输入槽 → 输出槽。
// 新增算子只需在 buildOperators 里加一条,不用改 API、校验或前端分支。
// 每个算子自带的参数(如日期格式)直接固化在 Run 闭包里。

type dateFormat struct {
	format string // 给人看的格式,如 DD/MM/YYYY
	layout string // Go 的时间布局
	slug   string // 进 ID 的 URL-safe 后缀
}

// dateFormats 是日期标准化算子支持的格式,加格式只需加一行。
var dateFormats = []dateFormat{
	{"YYYY-MM-DD", time.DateOnly, "ymd"},
	{"YYYY/MM/DD", "2006/01/02", "ymd_slash"},
	{"YYYY-M-D", "2006-1-2", "ymd_short"},
	{"YYYY/M/D", "2006/1/2", "ymd_short_slash"},
	{"DD/MM/YYYY", "02/01/2006", "dmy_slash"},
	{"D/M/YYYY", "2/1/2006", "dmy_short_slash"},
	{"MM/DD/YYYY", "01/02/2006", "mdy_slash"},
	{"M/D/YYYY", "1/2/2006", "mdy_short_slash"},
	{"DD-MM-YYYY", "02-01-2006", "dmy_dash"},
	{"MM-DD-YYYY", "01-02-2006", "mdy_dash"},
	{"M/D/YY", "1/2/06", "mdy_short"},
	{"M-D-YY", "1-2-06", "mdy_short_dash"},
	{"YYYY年M月D日", "2006年1月2日", "ymd_cn"},
}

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
	}
	for _, item := range dateFormats {
		defs = append(defs, dateOperator(item))
	}
	sort.Slice(defs, func(i, j int) bool { return defs[i].ID < defs[j].ID })
	return defs
}

func dateOperator(item dateFormat) OperatorDef {
	sample := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC).Format(item.layout)
	return OperatorDef{
		ID:      "normalize_date_" + item.slug,
		Name:    "日期标准化（" + item.format + "）",
		Summary: "按指定格式解析日期,统一转换成 YYYY-MM-DD。",
		Params:  "日期格式：" + item.format,
		Inputs:  []OperatorSlot{{Key: "value", Label: "日期"}},
		Outputs: []OperatorSlot{{Key: "value", Label: "日期"}},
		Samples: []map[string]string{{"value": sample}, {"value": "2026-12-05"}, {"value": "不是日期"}},
		Run: func(inputs map[string]string) (map[string]string, error) {
			value := strings.TrimSpace(inputs["value"])
			if value == "" {
				return map[string]string{}, nil
			}
			normalized, err := normalizeDate(value, item.layout)
			if err != nil {
				return nil, err
			}
			return map[string]string{"value": normalized}, nil
		},
	}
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

// normalizeDate 先按 ISO 直接解析,再按算子固定的布局解析。
func normalizeDate(value, layout string) (string, error) {
	if date, err := time.Parse(time.DateOnly, value); err == nil && date.Year() > 0 {
		return date.Format(time.DateOnly), nil
	}
	if date, err := time.Parse(layout, value); err == nil && date.Year() > 0 {
		return date.Format(time.DateOnly), nil
	}
	return "", fmt.Errorf("日期与配置格式 %s 不符", layoutName(layout))
}

func layoutName(layout string) string {
	for _, item := range dateFormats {
		if item.layout == layout {
			return item.format
		}
	}
	return layout
}
