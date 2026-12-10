package datasystem

import (
	"encoding/json"
	"testing"
)

func raw(value any) json.RawMessage {
	body, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return body
}

func TestRelatedSubjectsMatchesSameFieldAndValue(t *testing.T) {
	house := Subject{
		ID: "house-1", SubjectName: "A-102", SubjectType: "house",
		Attrs: map[string]Attribute{
			"fang_wu_bian_ma": {Type: "text", Label: "房屋编码", Value: raw("A102")},
			"mian_ji":         {Type: "number", Label: "面积", Value: raw(99)},
		},
	}
	others := []Subject{
		{ID: "p1", SubjectName: "张三", SubjectType: "people", Attrs: map[string]Attribute{
			"fang_wu_bian_ma": {Type: "text", Label: "房屋编码", Value: raw("A102")},
		}},
		// 业务键不同,中文名相同也不连:按名字猜会把无关档案连成一片。
		{ID: "p2", SubjectName: "李四", SubjectType: "people", Attrs: map[string]Attribute{
			"house_code": {Type: "text", Label: "房屋编码", Value: raw("A102")},
		}},
		// 小区名称人人相同,不连。
		{ID: "p5", SubjectName: "某小区", SubjectType: "community", Attrs: map[string]Attribute{
			"xiao_qu_ming_cheng": {Type: "text", Label: "小区名称", Value: raw("A102")},
		}},
		// 值不同,不连。
		{ID: "p3", SubjectName: "王五", SubjectType: "people", Attrs: map[string]Attribute{
			"fang_wu_bian_ma": {Type: "text", Label: "房屋编码", Value: raw("B204")},
		}},
		// 空值不连。
		{ID: "p4", SubjectName: "赵六", SubjectType: "people", Attrs: map[string]Attribute{
			"fang_wu_bian_ma": {Type: "text", Label: "房屋编码", Value: raw("  ")},
		}},
	}

	related := relatedSubjects(house, others)
	if len(related) != 1 {
		t.Fatalf("want 1 related, got %d: %+v", len(related), related)
	}
	if related[0].ID != "p1" || related[0].Links[0].Value != "A102" || related[0].Links[0].FieldKey != "fang_wu_bian_ma" {
		t.Fatalf("p1 link: %+v", related[0])
	}
}

func TestRelatedSubjectsNoSharedValue(t *testing.T) {
	house := Subject{ID: "house-1", Attrs: map[string]Attribute{
		"mian_ji": {Type: "number", Value: raw(99)},
	}}
	related := relatedSubjects(house, []Subject{{ID: "case-1", Attrs: map[string]Attribute{
		"mian_ji": {Type: "number", Value: raw(100)},
	}}})
	if len(related) != 0 {
		t.Fatalf("want no related, got %+v", related)
	}
}

func TestOriginGroupsMergeBySourceAndFile(t *testing.T) {
	subject := Subject{Attrs: map[string]Attribute{
		"xing_ming": {Type: "text", Label: "姓名"},
		"shou_ji":   {Type: "text"},
	}}
	history := subjectHistory{
		"xing_ming": {
			{Value: raw("张三"), UpdatedAt: "t1", Source: Origin{Kind: "import", SourceID: "s1", PipelineID: "p1", MappingID: "m1", FileName: "a.xlsx", Sheet: "Sheet1", Row: 2}},
			{Value: raw("张三丰"), UpdatedAt: "t2", Source: Origin{Kind: "import", SourceID: "s1", PipelineID: "p1", MappingID: "m1", FileName: "a.xlsx", Sheet: "Sheet1", Row: 2}},
		},
		"shou_ji": {
			{Value: raw("13800138000"), UpdatedAt: "t3", Source: Origin{Kind: "import", SourceID: "s1", PipelineID: "p1", MappingID: "m1", FileName: "a.xlsx", Sheet: "Sheet1", Row: 2}},
		},
		// 手工编辑不算构建来源。
		"subjectName": {{Value: raw("张三"), UpdatedAt: "t4", Source: Origin{Kind: "manual"}}},
	}

	origins := originGroups(subject, history)
	if len(origins) != 1 {
		t.Fatalf("want 1 origin, got %+v", origins)
	}
	origin := origins[0]
	if origin.SourceID != "s1" || origin.LastUpdatedAt != "t3" || origin.Rows != 1 {
		t.Fatalf("origin meta: %+v", origin)
	}
	// 排序按字节:ASCII 的 shou_ji 排在中文「姓名」之前。
	if len(origin.Fields) != 2 || origin.Fields[0] != "shou_ji" || origin.Fields[1] != "姓名" {
		t.Fatalf("origin fields must use label with key fallback: %+v", origin.Fields)
	}
}
