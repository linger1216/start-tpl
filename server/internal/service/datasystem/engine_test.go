package datasystem

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func TestGovernWorkbookUsesExcelRowsAndOriginalHeaders(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetName("Sheet1", "房屋"); err != nil {
		t.Fatal(err)
	}
	for cell, value := range map[string]string{
		"A2": "房屋编号", "B2": "负责人", "C2": "登记日期", "D2": "导出时间",
		"D3": "忽略", "A4": " 0001 ", "B4": " 张三（0012345） ", "C4": "2026-12-05",
	} {
		if err := book.SetCellStr("房屋", cell, value); err != nil {
			t.Fatal(err)
		}
	}
	file, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	source := SourceConfig{Excel: &ExcelSource{Sheet: "房屋", HeaderRow: 2, DataStartRow: 3}, Fields: []SourceField{
		{Key: "房屋编码", Label: "房屋编号"},
		{Key: "联系人", Label: "负责人"},
		{Key: "登记日期", Label: "登记日期"},
	}}
	steps := []Step{
		{OperatorID: "trim", Inputs: map[string]string{"value": "房屋编码"}, Outputs: map[string]string{"value": "房屋编码"}},
		{OperatorID: "split_contact", Inputs: map[string]string{"value": "联系人"},
			Outputs: map[string]string{"name": "姓名", "phone": "手机号"}},
		{OperatorID: "normalize_date", Inputs: map[string]string{"value": "登记日期"},
			Outputs: map[string]string{"value": "标准日期"}},
	}
	output := OutputSchema{Fields: []OutputField{
		{Key: "房屋编码", Type: "text"},
		{Key: "姓名", Type: "text"},
		{Key: "手机号", Type: "text"},
		{Key: "标准日期", Type: "date"},
	}}
	rows, issues, err := GovernWorkbook(file.Bytes(), source, steps, output)
	if err != nil || len(issues) != 0 || len(rows) != 1 || rows[0].Row != 4 {
		t.Fatalf("rows=%+v issues=%+v err=%v", rows, issues, err)
	}
	for key, expected := range map[string]struct{ value, header string }{
		"房屋编码": {"\"0001\"", "房屋编号"},
		"姓名":   {"\"张三\"", "负责人"},
		"手机号":  {"\"0012345\"", "负责人"},
		"标准日期": {"\"2026-12-05 00:00:00\"", "登记日期"},
	} {
		got := rows[0].Values[key]
		if string(got.Value) != expected.value || len(got.InputHeaders) != 1 || got.InputHeaders[0] != expected.header {
			t.Errorf("%s=%+v, want %+v", key, got, expected)
		}
	}
	source.Fields[0].Label = "缺失列"
	_, issues, err = GovernWorkbook(file.Bytes(), source, steps, output)
	if err != nil || len(issues) != 1 || !issues[0].Blocking || issues[0].Row != 2 {
		t.Fatalf("missing header issues=%+v err=%v", issues, err)
	}
}

func TestGovernWorkbookKeepsNativeExcelDateAndNumericValues(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetSheetRow("Sheet1", "A1", &[]string{"编码", "日期", "金额"}); err != nil {
		t.Fatal(err)
	}
	if err := book.SetSheetRow("Sheet1", "A2", &[]any{87, time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC), 1234.9876}); err != nil {
		t.Fatal(err)
	}
	zeroPad := "0000"
	for cell, style := range map[string]excelize.Style{
		"A2": {CustomNumFmt: &zeroPad}, "B2": {NumFmt: 14}, "C2": {NumFmt: 4},
	} {
		styleID, err := book.NewStyle(&style)
		if err != nil {
			t.Fatal(err)
		}
		if err = book.SetCellStyle("Sheet1", cell, cell, styleID); err != nil {
			t.Fatal(err)
		}
	}
	file, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	config := SourceConfig{Excel: &ExcelSource{Sheet: "Sheet1", HeaderRow: 1, DataStartRow: 2}, Fields: []SourceField{
		{Key: "编码", Label: "编码"}, {Key: "日期", Label: "日期"}, {Key: "金额", Label: "金额"},
	}}
	output := OutputSchema{Fields: []OutputField{
		{Key: "编码", Type: "text", FromRaw: "编码"},
		{Key: "日期", Type: "date", FromRaw: "日期"},
		{Key: "金额", Type: "number", FromRaw: "金额"},
	}}
	rows, issues, err := GovernWorkbook(file.Bytes(), config, nil, output)
	if err != nil || len(issues) != 0 || len(rows) != 1 {
		t.Fatalf("rows=%+v issues=%+v err=%v", rows, issues, err)
	}
	for key, expected := range map[string]string{"编码": "\"0087\"", "日期": "\"2026-12-05 00:00:00\"", "金额": "1234.9876"} {
		if value := rows[0].Values[key].Value; string(value) != expected {
			t.Errorf("%s=%s, want %s", key, value, expected)
		}
	}
}

func TestGovernWorkbookReportsInvalidTypedInputsAtEveryRow(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	cells := map[string]string{"A1": "是否有效", "A2": "null", "A5": "以后再说", "A7": "false"}
	for position, value := range cells {
		if err := book.SetCellStr("Sheet1", position, value); err != nil {
			t.Fatal(err)
		}
	}
	file, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	config := SourceConfig{Excel: &ExcelSource{Sheet: "Sheet1", HeaderRow: 1, DataStartRow: 2}, Fields: []SourceField{{Key: "有效", Label: "是否有效"}}}
	output := OutputSchema{Fields: []OutputField{{Key: "有效", Type: "boolean", FromRaw: "有效"}}}
	rows, issues, err := GovernWorkbook(file.Bytes(), config, nil, output)
	if err != nil || len(rows) != 3 || len(issues) != 2 || !issues[0].Blocking || !issues[1].Blocking || issues[0].Row != 2 || issues[1].Row != 5 {
		t.Fatalf("rows=%+v issues=%+v err=%v", rows, issues, err)
	}
	if value := rows[2].Values["有效"].Value; string(value) != "false" {
		t.Fatalf("row 7 value=%s", value)
	}
}

func TestConfigurationReferencesRespectGovernanceOrder(t *testing.T) {
	source := SourceConfig{Excel: &ExcelSource{Sheet: "Sheet1", HeaderRow: 1, DataStartRow: 2}, Fields: []SourceField{{Key: "日期原文", Label: "登记日期"}}}
	output := OutputSchema{Fields: []OutputField{{Key: "登记日期", Type: "date"}}}
	steps := []Step{
		{OperatorID: "trim", Inputs: map[string]string{"value": "日期原文"}, Outputs: map[string]string{"value": "整理日期"}},
		{OperatorID: "normalize_date", Inputs: map[string]string{"value": "整理日期"}, Outputs: map[string]string{"value": "登记日期"}},
	}
	if err := ValidatePipeline(source, steps, output); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePipeline(source, []Step{steps[1], steps[0]}, output); err == nil {
		t.Fatal("a governance step referenced an output that has not been produced yet")
	}
	mapping := MappingConfig{
		MatchStrategies: []MatchStrategy{{Key: "A", Match: map[string]string{"登记日期": "登记日期"}}},
		FieldMap:        map[string]FieldMap{"上次登记日期": {From: []string{"已删除输出"}}},
	}
	if err := ValidateMapping(output, mapping); err == nil {
		t.Fatal("a mapping referenced a deleted output")
	}
}

func TestComputePreviewFallsBackToLaterStrategy(t *testing.T) {
	mapping := engineTestMapping()
	first := engineTestSubject("first", "H001", "东庭", "1")
	second := engineTestSubject("second", "H002", "西庭", "1")
	rows := []GovernedRow{
		{Row: 2, Values: engineTestValues(map[string]string{"编码": "\"H001\"", "门牌": "\"12号A\""})},
		{Row: 3, Values: engineTestValues(map[string]string{"编码": "\"H003\"", "标准地址": "\"西庭\"", "门牌": "\"13号\""})},
		{Row: 4, Values: engineTestValues(map[string]string{"片区": "\"西庭\"", "幢": "\"1\"", "门牌": "\"14号\""})},
	}
	changes, issues, matched := ComputePreview("房屋.xlsx", Source{ID: "src", Name: "房屋台账", Config: SourceConfig{Excel: &ExcelSource{Sheet: "房屋"}}}, Pipeline{ID: "p"}, []Mapping{mapping}, []Subject{second, first}, rows)
	// 第 3 行主策略没命中,退到地址策略命中 second;第 3、4 行都要写同一个字段,冲突后都丢弃。
	if len(changes) != 1 || changes[0].SubjectID != "first" || changes[0].Source.Row != 2 || changes[0].Source.OutputField != "门牌" {
		t.Fatalf("changes=%+v", changes)
	}
	if len(matched) != 2 || matched[0] != "first" || matched[1] != "second" {
		t.Fatalf("matched=%v", matched)
	}
	if len(issues) != 2 || issues[0].Code != "field_conflict" || issues[1].Code != "field_conflict" {
		t.Fatalf("issues=%+v", issues)
	}
}

func TestComputePreviewUsesPreImportValuesAndKeepsTypedZero(t *testing.T) {
	mapping := engineTestMapping()
	mapping.Mapping.FieldMap["数"] = FieldMap{From: []string{"数值"}, WriteMode: "fill_empty"}
	mapping.Mapping.FieldMap["启用"] = FieldMap{From: []string{"状态"}, WriteMode: "fill_empty"}
	subject := engineTestSubject("first", "H001", "东庭", "1")
	subject.Attrs["数"] = Attribute{Type: "number", Value: json.RawMessage("0")}
	subject.Attrs["启用"] = Attribute{Type: "boolean", Value: json.RawMessage("false")}
	subject.Attrs["门牌号"] = Attribute{Type: "text", Value: json.RawMessage("\"12号\"")}
	rows := []GovernedRow{
		{Row: 2, Values: engineTestValues(map[string]string{"编码": "\"H001\"", "门牌": "\"12号\"", "数值": "3", "状态": "true"})},
		{Row: 3, Values: engineTestValues(map[string]string{"编码": "\"H001\"", "门牌": "\"12号A\"", "数值": "4", "状态": "true"})},
	}
	changes, issues, _ := ComputePreview("房屋.xlsx", Source{}, Pipeline{}, []Mapping{mapping}, []Subject{subject}, rows)
	if len(changes) != 0 {
		t.Fatalf("conflict and filled attributes must not be altered: %+v", changes)
	}
	counts := map[string]int{}
	for _, issue := range issues {
		counts[issue.Code]++
	}
	if counts["field_conflict"] != 2 || counts["target_filled"] != 4 {
		t.Fatalf("issues=%+v", issues)
	}
	if !EqualValue(json.RawMessage("1e2"), json.RawMessage("100.0")) ||
		EqualValue(json.RawMessage("9007199254740992"), json.RawMessage("9007199254740993")) {
		t.Fatal("numeric equality must preserve precision and ignore notation")
	}
}

func TestComputePreviewCreatesSubjectWhenMissing(t *testing.T) {
	mapping := engineTestMapping()
	mapping.Mapping.OnMissing = "create"
	rows := []GovernedRow{
		{Row: 2, Values: engineTestValues(map[string]string{"编码": "\"H999\"", "门牌": "\"9号\""})},
	}
	changes, issues, matched := ComputePreview("房屋.xlsx", Source{}, Pipeline{}, []Mapping{mapping}, nil, rows)
	if len(changes) != 1 || len(matched) != 0 {
		t.Fatalf("changes=%+v matched=%v", changes, matched)
	}
	change := changes[0]
	if change.SubjectName != "" || change.SubjectType != "house" || change.FieldKey != "门牌号" {
		t.Fatalf("change=%+v", change)
	}
	codes := map[string]bool{}
	for _, issue := range issues {
		codes[issue.Code] = true
	}
	if !codes["subject_created"] || codes["subject_not_found"] {
		t.Fatalf("issues=%+v", issues)
	}
}

func TestComputePreviewNamesNewSubjectAfterIdentityField(t *testing.T) {
	mapping := Mapping{
		ID: "m", TargetSubjectType: "people",
		Mapping: MappingConfig{
			MatchStrategies: []MatchStrategy{{Key: "手机", Match: map[string]string{"手机号": "手机号"}}},
			FieldMap: map[string]FieldMap{
				"手机号": {From: []string{"手机号"}},
				"姓名":  {From: []string{"姓名"}},
			},
			OnMissing: "create",
		},
	}
	rows := []GovernedRow{{Row: 2, Values: engineTestValues(map[string]string{"手机号": `"13800000000"`, "姓名": `"刘宇航"`})}}
	changes, _, _ := ComputePreview("人员.xlsx", Source{}, Pipeline{}, []Mapping{mapping}, nil, rows)
	if len(changes) == 0 {
		t.Fatal("want a new subject")
	}
	// 名称取「姓名」这一列,不取查找条件里的手机号。
	if changes[0].SubjectName != "刘宇航" {
		t.Fatalf("subject name = %q", changes[0].SubjectName)
	}
}

func TestComputePreviewPresenceAndOverwrite(t *testing.T) {
	mapping := engineTestMapping()
	mapping.Mapping.FieldMap = map[string]FieldMap{
		// 档案里没有「新字段」才建;已有「门牌号」则跳过不动。
		"新字段": {From: []string{"门牌"}, WriteMode: "update", Presence: "missing"},
		"门牌号": {From: []string{"门牌"}, WriteMode: "update", Presence: "missing"},
		// 只在已有字段写:档案没有「只写已有」时跳过。
		"只写已有": {From: []string{"门牌"}, WriteMode: "update", Presence: "existing"},
		// overwrite 连相同值也写:备注当前就是 12号,仍要落一次变更。
		"备注": {From: []string{"门牌"}, WriteMode: "overwrite"},
	}
	subject := engineTestSubject("first", "H001", "东庭", "1")
	subject.Attrs["门牌号"] = Attribute{Type: "text", Value: engineTestJSON("12号")}
	subject.Attrs["备注"] = Attribute{Type: "text", Value: engineTestJSON("12号")}
	rows := []GovernedRow{
		{Row: 2, Values: engineTestValues(map[string]string{"编码": "\"H001\"", "门牌": "\"12号\""})},
	}
	changes, issues, _ := ComputePreview("房屋.xlsx", Source{}, Pipeline{}, []Mapping{mapping}, []Subject{subject}, rows)
	created, overwritten := map[string]bool{}, map[string]bool{}
	for _, change := range changes {
		switch change.FieldKey {
		case "新字段":
			created["新字段"] = true
		case "备注":
			overwritten["备注"] = true
		case "门牌号":
			t.Fatalf("missing-only presence must not touch an existing field: %+v", changes)
		case "只写已有":
			t.Fatalf("existing-only presence must not create a field: %+v", changes)
		}
	}
	if !created["新字段"] || !overwritten["备注"] {
		t.Fatalf("changes=%+v", changes)
	}
	codes := map[string]int{}
	for _, issue := range issues {
		codes[issue.Code]++
		if issue.Code == "same_value" {
			t.Fatalf("overwrite must not skip equal values: %+v", issues)
		}
	}
	if codes["target_exists"] != 1 || codes["field_missing"] != 1 {
		t.Fatalf("issues=%+v", issues)
	}
}

func TestComputePreviewReportsAmbiguousMatchAndDeduplicatesSameValue(t *testing.T) {
	mapping := engineTestMapping()
	first := engineTestSubject("first", "H001", "东庭", "1")
	second := engineTestSubject("second", "H002", "东庭", "2")
	rows := []GovernedRow{
		{Row: 4, Values: engineTestValues(map[string]string{"编码": "\"H001\"", "门牌": "\"12号A\""})},
		{Row: 2, Values: engineTestValues(map[string]string{"标准地址": "\"东庭\"", "门牌": "\"12号B\""})},
		{Row: 3, Values: engineTestValues(map[string]string{"编码": "\"H001\"", "门牌": "\"12号A\""})},
	}
	changes, issues, _ := ComputePreview("房屋.xlsx", Source{}, Pipeline{}, []Mapping{mapping}, []Subject{second, first}, rows)
	if len(changes) != 1 || changes[0].Source.Row != 3 {
		t.Fatalf("changes=%+v", changes)
	}
	if len(issues) != 2 || issues[0].Row != 2 || issues[0].Code != "ambiguous_subject" || issues[1].Row != 4 || issues[1].Code != "duplicate_value" {
		t.Fatalf("issues=%+v", issues)
	}
}

func TestComputePreviewConflictsOnDifferentTypesForANewField(t *testing.T) {
	first := engineTestMapping()
	first.Mapping.FieldMap = map[string]FieldMap{"新增字段": {From: []string{"门牌"}}}
	second := engineTestMapping()
	second.ID = "m2"
	second.Mapping.FieldMap = map[string]FieldMap{"新增字段": {From: []string{"日期"}}}
	subject := engineTestSubject("first", "H001", "东庭", "1")
	row := GovernedRow{Row: 2, Values: engineTestValues(map[string]string{"编码": "\"H001\"", "门牌": "\"2026-12-05\""})}
	row.Values["日期"] = GovernedValue{Type: "date", Value: engineTestJSON("2026-12-05")}
	changes, issues, _ := ComputePreview("房屋.xlsx", Source{}, Pipeline{}, []Mapping{first, second}, []Subject{subject}, []GovernedRow{row})
	if len(changes) != 0 || len(issues) != 2 || issues[0].Code != "field_conflict" || issues[1].Code != "field_conflict" {
		t.Fatalf("different types cannot decide the same new attribute: changes=%+v issues=%+v", changes, issues)
	}
}

func engineTestMapping() Mapping {
	return Mapping{
		ID: "m", TargetSubjectType: "house",
		Mapping: MappingConfig{
			MatchStrategies: []MatchStrategy{
				{Key: "A", Match: map[string]string{"编码": "编码"}},
				{Key: "B", Match: map[string]string{"地址": "标准地址"}},
				{Key: "C", Match: map[string]string{"地址": "片区", "楼号": "幢"}},
			},
			FieldMap: map[string]FieldMap{"门牌号": {From: []string{"门牌"}}},
		},
	}
}

func engineTestSubject(id, code, address, building string) Subject {
	return Subject{ID: id, SubjectName: "房屋 " + id, SubjectType: "house", Status: 1, Attrs: map[string]Attribute{
		"编码": {Type: "text", Value: engineTestJSON(code)},
		"地址": {Type: "text", Value: engineTestJSON(address)},
		"楼号": {Type: "text", Value: engineTestJSON(building)},
	}}
}

func engineTestJSON(value string) json.RawMessage {
	result, _ := json.Marshal(value)
	return result
}

func engineTestValues(values map[string]string) map[string]GovernedValue {
	result := make(map[string]GovernedValue, len(values))
	for key, value := range values {
		valueType := "text"
		if value == "true" || value == "false" {
			valueType = "boolean"
		} else if value[0] != '"' {
			valueType = "number"
		}
		result[key] = GovernedValue{Type: valueType, Value: json.RawMessage(value), InputHeaders: []string{key}}
	}
	return result
}

func TestNumericValuesSurviveJSONStorage(t *testing.T) {
	for _, value := range []string{"0", "12.50", "9007199254740991", "0.12345678901234568", "1e-8"} {
		if _, err := ParseValue("number", value); err != nil {
			t.Errorf("number %s should be supported: %v", value, err)
		}
	}
	for _, value := range []string{"9007199254740993", "0.12345678901234567890123456789", "1e-400"} {
		if _, err := ParseValue("number", value); err == nil {
			t.Errorf("number %s loses precision and must be rejected", value)
		}
	}
}

func TestReadSourceHeadersFallsBackToBusinessKey(t *testing.T) {
	columns, issues := readSourceHeaders(
		SourceConfig{Fields: []SourceField{{Key: "街镇", Label: "所属街镇"}}},
		1,
		[]string{"街镇"},
	)
	if len(issues) != 0 {
		t.Fatalf("issues=%+v", issues)
	}
	if len(columns) != 1 || columns[0].key != "街镇" || columns[0].index != 0 {
		t.Fatalf("columns=%+v", columns)
	}
}
