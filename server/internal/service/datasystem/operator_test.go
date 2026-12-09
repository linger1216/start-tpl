package datasystem

import (
	"strings"
	"testing"
)

func TestOperatorRegistryHasStableSlots(t *testing.T) {
	trim, found := FindOperator("trim")
	if !found || len(trim.Inputs) != 1 || len(trim.Outputs) != 1 {
		t.Fatalf("trim 注册项缺失或槽位不符: %+v", trim)
	}
	split, found := FindOperator("split_contact")
	if !found || len(split.Outputs) != 2 {
		t.Fatalf("split_contact 应有两个输出槽: %+v", split)
	}
	if _, found := FindOperator("normalize_date"); !found {
		t.Fatal("日期标准化应按稳定 ID 注册")
	}
	if _, found := FindOperator("normalize_date_dmy_slash"); found {
		t.Fatal("日期标准化只保留一个,不应再有按格式拆分的算子")
	}
	if _, found := FindOperator("nope"); found {
		t.Fatal("未知 ID 不应被找到")
	}
	for _, def := range ListOperators("") {
		if strings.ContainsAny(def.ID, "/ ") {
			t.Fatalf("算子 ID 必须 URL-safe: %q", def.ID)
		}
		if def.Run == nil {
			t.Fatalf("算子 %s 缺少执行函数", def.ID)
		}
	}
}

func TestListOperatorsFiltersKeyword(t *testing.T) {
	defs := ListOperators("")
	for _, id := range []string{"trim", "clean_text", "split_contact", "normalize_date",
		"normalize_street", "normalize_gender", "normalize_mobile"} {
		if _, found := FindOperator(id); !found {
			t.Fatalf("内置算子 %s 应存在,实际目录: %+v", id, defs)
		}
	}
	if results := ListOperators("日期标准化"); len(results) != 1 || results[0].ID != "normalize_date" {
		t.Fatalf("日期标准化只应命中一个算子: %+v", results)
	}
	if results := ListOperators("手机号"); len(results) != 2 {
		t.Fatalf("按说明过滤「手机号」应命中联系人拆分与手机号规范: %+v", results)
	}
	if results := ListOperators("去除空格"); len(results) != 1 || results[0].ID != "trim" {
		t.Fatalf("「去除空格」应只命中 trim: %+v", results)
	}
}

func TestStreetAndGenderOperators(t *testing.T) {
	streets := map[string]string{
		"浦锦":         "浦锦街道",
		"浦锦街道":       "浦锦街道",
		"江川路街道办":     "江川路街道",
		"江川":         "江川路街道",
		"莘庄":         "莘庄镇",
		"莘庄镇":        "莘庄镇",
		"莘庄工业区":      "开发区管委会",
		"莘庄工业":       "开发区管委会",
		"工业区":        "开发区管委会",
		"工业区管委会":     "开发区管委会",
		"开发区":        "开发区管委会",
		"上海市闵行区开发区":  "开发区管委会",
		"上海市闵行区浦锦街道": "浦锦街道",
		"七宝":         "七宝镇",
		"七宝镇":        "七宝镇",
		"古美":         "古美路街道",
		"新虹":         "新虹街道",
		"颛桥":         "颛桥镇",
		"华漕":         "华漕镇",
		"虹桥":         "虹桥镇",
		"梅陇":         "梅陇镇",
		"吴泾":         "吴泾镇",
		"马桥":         "马桥镇",
		"浦江":         "浦江镇",
		" 吴泾 ":       "吴泾镇",
		"浦东新区陆家嘴":    "浦东新区陆家嘴",
		"":           "",
	}
	for input, want := range streets {
		if got := normalizeStreet(input); got != want {
			t.Fatalf("normalizeStreet(%q)=%q, want %q", input, got, want)
		}
	}
	// 14 个街镇的样例必须在预览里全部出现,一个都不能少。
	streetOp, _ := FindOperator("normalize_street")
	if len(streetOp.Samples) != 14 {
		t.Fatalf("街镇规范应有 14 条预览样例,实际 %d", len(streetOp.Samples))
	}
	wantNames := []string{"江川路街道", "古美路街道", "新虹街道", "浦锦街道",
		"莘庄镇", "七宝镇", "颛桥镇", "华漕镇", "虹桥镇", "梅陇镇", "吴泾镇", "马桥镇", "浦江镇", "开发区管委会"}
	seen := map[string]bool{}
	for _, sample := range streetOp.Samples {
		seen[normalizeStreet(sample["value"])] = true
	}
	for _, name := range wantNames {
		if !seen[name] {
			t.Fatalf("预览样例缺少街镇 %s,已有 %v", name, seen)
		}
	}
	genders := map[string]string{
		"man": "男", "Male": "男", "男性": "男", "M": "男", "1": "男",
		"female": "女", "woman": "女", "女性": "女", "F": "女", "0": "女",
		"不详": "未知", "x": "未知", "": "",
	}
	for input, want := range genders {
		if got := normalizeGender(input); got != want {
			t.Fatalf("normalizeGender(%q)=%q, want %q", input, got, want)
		}
	}
	if got, err := normalizeMobile("+86 138-0013-8000"); err != nil || got != "13800138000" {
		t.Fatalf("手机号应按 11 位规范化: %q %v", got, err)
	}
	if _, err := normalizeMobile("12345"); err == nil {
		t.Fatal("位数不对的手机号应报错")
	}
	if got := extractDigits("编号：Ａ-２０２４-001"); got != "2024001" {
		t.Fatalf("提取数字应处理全角: %q", got)
	}
	if got := normalizeWidth("ＡＢ１２　张"); got != "AB12 张" {
		t.Fatalf("全半角统一结果不符: %q", got)
	}
}

func TestNormalizeNumberUnitOperators(t *testing.T) {
	cases := []struct{ value, want string }{
		{"122 ㎡", "122"},
		{"76平方米", "76"},
		{"99.5 平米", "99.5"},
		{"1,024.5 ㎡", "1024.5"},
		{"120 人", "120"},
		{"1,234 个", "1234"},
		{"￥1,234.50", "1234.5"},
		{"1200元", "1200"},
		{"3.5万元", "35000"},
		{"2亿", "200000000"},
	}
	for _, item := range cases {
		got, err := normalizeNumberUnit(item.value, []string{"平方米", "平方公尺", "平米", "㎡", "m²", "m2", "人民币", "亿元", "万元", "亿", "万", "元", "人", "名", "户", "个", "台", "套", "间", "件", "条", "只"}, map[string]float64{"亿元": 1e8, "亿": 1e8, "万元": 1e4, "万": 1e4})
		if err != nil || got != item.want {
			t.Fatalf("normalizeNumberUnit(%q)=%q,%v want %q", item.value, got, err, item.want)
		}
	}
	if _, err := normalizeNumberUnit("很大", []string{"㎡"}, nil); err == nil {
		t.Fatal("非数值应报错")
	}
	// 注册表里能看到三个新算子。
	for _, id := range []string{"normalize_area", "normalize_count", "normalize_money"} {
		if _, ok := FindOperator(id); !ok {
			t.Fatalf("缺少算子 %s", id)
		}
	}
}

func TestNormalizeTextOperator(t *testing.T) {
	cases := map[string]string{
		" B204 ":         "B204",
		"江川路街道兰坪路２８ 号":   "江川路街道兰坪路28号",
		"张\u200b三\u3000": "张三",
		"A-001\t":        "A-001",
		"上海市 闵行区 江川路":    "上海市闵行区江川路",
	}
	for input, want := range cases {
		if got := normalizeText(input); got != want {
			t.Fatalf("normalizeText(%q)=%q, want %q", input, got, want)
		}
	}
}

func TestNormalizeDateRepairsCleanedInput(t *testing.T) {
	operator, found := FindOperator("normalize_date")
	if !found {
		t.Fatal("缺少 normalize_date")
	}
	// 前置「通用清洗」会删掉空白和加号,日期标准化的输入因此变形。
	cases := map[string]string{
		"2024-11-1909:30":          "2024-11-19 09:30:00",
		"2023-11-27T09:30:0008:00": "2023-11-27 09:30:00",
		"2023-11-19":               "2023-11-19 00:00:00",
	}
	for input, want := range cases {
		outputs, err := operator.Run(map[string]string{"value": input}, map[string]string{})
		if err != nil || outputs["value"] != want {
			t.Fatalf("normalize_date(%q)=%q,%v want %q", input, outputs["value"], err, want)
		}
	}
}

func TestNormalizeDateFormats(t *testing.T) {
	cases := []struct{ value, format, want string }{
		{"2024-03-05", "", "2024-03-05 00:00:00"},
		{"2024/3/5", "", "2024-03-05 00:00:00"},
		{"20240307", "", "2024-03-07 00:00:00"},
		{"2024年3月8日", "", "2024-03-08 00:00:00"},
		{"2024/3/5", "年/月/日", "2024-03-05 00:00:00"},
		{"20240307", "年月日", "2024-03-07 00:00:00"},
		{"2024-03-05 9:30:00", "年-月-日 时:分:秒", "2024-03-05 09:30:00"},
		{"03/05/2024", "月/日/年", "2024-03-05 00:00:00"},
		{"2017", "", "2017-01-01 00:00:00"},
		{"1996年", "", "1996-01-01 00:00:00"},
		{"2017-03", "", "2017-03-01 00:00:00"},
		{"1996年5月", "", "1996-05-01 00:00:00"},
	}
	for _, item := range cases {
		var layouts []string
		if item.format != "" {
			layouts = dateParamLayouts(item.format)
		}
		got, err := normalizeDateLayout(item.value, layouts)
		if err != nil || got != item.want {
			t.Fatalf("normalizeDateLayout(%q,%q)=%q,%v want %q", item.value, item.format, got, err, item.want)
		}
	}
	// 显式选定的输入格式优先于自动识别:同样的月/日写法按「日/月/年」读。
	if got, err := normalizeDateLayout("03/05/2024", dateParamLayouts("日/月/年")); err != nil || got != "2024-05-03 00:00:00" {
		t.Fatalf("显式格式未生效: %q,%v", got, err)
	}
	// 输出格式参数:同一个值按用户选的粒度输出。
	formats := map[string]string{
		"年": "2017", "年-月": "2017-03", "年-月-日": "2017-03-05", "": "2017-03-05 09:30:00",
	}
	for output, want := range formats {
		layout := dateOutputLayouts[output]
		if layout == "" {
			layout = dateTimeLayout
		}
		date, err := parseDateLayout("2017-03-05 09:30:00", nil)
		if err != nil {
			t.Fatalf("解析失败: %v", err)
		}
		if got := date.Format(layout); got != want {
			t.Fatalf("输出格式 %q=%q want %q", output, got, want)
		}
	}
}

func TestPreviewScheduleTimes(t *testing.T) {
	times, err := PreviewSchedule("interval", 3600, "")
	if err != nil || len(times) != previewScheduleCount {
		t.Fatalf("间隔调度应给出 %d 次时间: %v %v", previewScheduleCount, times, err)
	}
	for index := 1; index < len(times); index++ {
		if times[index] <= times[index-1] {
			t.Fatalf("运行时间应递增: %v", times)
		}
	}
	if _, err := PreviewSchedule("cron", 0, "not a cron"); err == nil {
		t.Fatal("非法 Cron 应报错")
	}
	if times, err := PreviewSchedule("manual", 0, ""); err != nil || len(times) != 0 {
		t.Fatalf("手动调度没有运行时间: %v %v", times, err)
	}
}

func TestCleanTextOperator(t *testing.T) {
	cases := map[string]string{
		"张 三　":            "张三",
		"李四（13800138000）": "李四13800138000",
		"A-001\t":         "A001",
		"a​b\x00!":        "ab",
		" José Núñez ":    "JoséNúñez",
	}
	for input, want := range cases {
		got := cleanText(input)
		if got != want {
			t.Fatalf("cleanText(%q)=%q, want %q", input, got, want)
		}
	}
}

func TestValidatePipelineChecksSlots(t *testing.T) {
	source := SourceConfig{Excel: &ExcelSource{Sheet: "S", HeaderRow: 1, DataStartRow: 2}, Fields: []SourceField{{Key: "a", Label: "A"}}}
	output := OutputSchema{Fields: []OutputField{{Key: "a", Type: "text"}}}
	if err := ValidatePipeline(source, []Step{{OperatorID: ""}}, output); err == nil {
		t.Fatal("缺少 operatorId 的步骤应被拒绝")
	}
	unknown := Step{OperatorID: "nope", Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"value": "a"}}
	if err := ValidatePipeline(source, []Step{unknown}, output); err == nil || !strings.Contains(err.Error(), "未知的治理算子") {
		t.Fatalf("未知算子应报错: %v", err)
	}
	missingInput := Step{OperatorID: "trim", Outputs: map[string]string{"value": "a"}}
	if err := ValidatePipeline(source, []Step{missingInput}, output); err == nil {
		t.Fatal("缺少输入槽绑定应被拒绝")
	}
	duplicate := Step{OperatorID: "split_contact",
		Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"name": "x", "phone": "x"}}
	if err := ValidatePipeline(source, []Step{duplicate}, OutputSchema{Fields: []OutputField{{Key: "x", Type: "text"}}}); err == nil {
		t.Fatal("同一算子两个输出槽绑定同一业务键应被拒绝")
	}
	ok := Step{OperatorID: "trim", Inputs: map[string]string{"value": "a"}, Outputs: map[string]string{"value": "a"}}
	if err := ValidatePipeline(source, []Step{ok}, output); err != nil {
		t.Fatalf("合法步骤应通过: %v", err)
	}
	unknownParam := Step{OperatorID: "trim", Inputs: map[string]string{"value": "a"},
		Outputs: map[string]string{"value": "a"}, Params: map[string]string{"nope": "x"}}
	if err := ValidatePipeline(source, []Step{unknownParam}, output); err == nil || !strings.Contains(err.Error(), "未知的参数") {
		t.Fatalf("未知参数应报错: %v", err)
	}
	splitStep := Step{OperatorID: "split_contact", Inputs: map[string]string{"value": "a"},
		Outputs: map[string]string{"name": "n", "phone": "p"}, Params: map[string]string{"separator": ","}}
	if err := ValidatePipeline(source, []Step{splitStep},
		OutputSchema{Fields: []OutputField{{Key: "n", Type: "text"}, {Key: "p", Type: "text"}}}); err != nil {
		t.Fatalf("带自定义分隔符的联系人拆分应通过: %v", err)
	}
}

func TestNormalizeIDCard(t *testing.T) {
	cases := map[string]string{
		"11010519491231002X":   "11010519491231002X",
		"110105 19491231 002x": "11010519491231002X",
		"110105-19491231-002X": "11010519491231002X",
		"１１０１０５１９４９１２３１００２Ｘ": "11010519491231002X",
	}
	for input, want := range cases {
		got, err := normalizeIDCard(input)
		if err != nil || got != want {
			t.Fatalf("normalizeIDCard(%q) = %q, %v; 期望 %q", input, got, err, want)
		}
	}
	if got, err := normalizeIDCard("  "); err != nil || got != "" {
		t.Fatalf("空值应原样返回空: %q, %v", got, err)
	}
	for _, bad := range []string{"110105194912310021", "12345", "11010519491231002"} {
		if _, err := normalizeIDCard(bad); err == nil {
			t.Fatalf("非法身份证号 %q 应报错", bad)
		}
	}
	if operator, found := FindOperator("normalize_id_card"); !found || operator.Type != "" {
		t.Fatalf("身份证算子应注册且不改变输出类型: %+v", operator)
	}
}
