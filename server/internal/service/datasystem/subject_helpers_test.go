package datasystem

import (
	"strings"
	"testing"
)

// 校验档案字段业务键允许常见中文键并拒绝空白、控制字符和超长键。
func TestValidSubjectFieldKeyRejectsBadKeys(t *testing.T) {
	if !validSubjectFieldKey("手机号") || !validSubjectFieldKey("xing_ming") {
		t.Fatal("常见业务键应合法")
	}
	longest := strings.Repeat("字", 128)
	if !validSubjectFieldKey(longest) {
		t.Fatal("128 个字符的业务键应合法")
	}
	for _, key := range []string{"", " 手机号", "手机号 ", "a\nb", "a\x00b", strings.Repeat("字", 129)} {
		if validSubjectFieldKey(key) {
			t.Fatalf("业务键 %q 应被拒绝", key)
		}
	}
}

// 校验字段历史分页按最新写入在前返回，并补全版本号与写入前取值。
func TestHistoryPageReturnsNewestFirstWithVersions(t *testing.T) {
	events := []HistoryEvent{
		{Value: raw("v1")},
		{Value: raw("v2")},
		{Value: raw("v3")},
		{Value: raw("v4")},
		{Value: raw("v5")},
	}
	first := historyPage(events, 1, 2)
	if len(first) != 2 || first[0].Version != 5 || first[1].Version != 4 {
		t.Fatalf("第一页应返回版本 5、4: %+v", first)
	}
	if string(first[0].Value) != `"v5"` || string(first[1].Value) != `"v4"` {
		t.Fatalf("版本值错误: %+v", first)
	}
	if !first[0].BeforePresent || string(first[0].Before) != `"v4"` || !first[1].BeforePresent || string(first[1].Before) != `"v3"` {
		t.Fatalf("写入前取值错误: %+v", first)
	}
	second := historyPage(events, 2, 2)
	if len(second) != 2 || second[0].Version != 3 || second[1].Version != 2 {
		t.Fatalf("第二页版本错误: %+v", second)
	}
	third := historyPage(events, 3, 2)
	if len(third) != 1 || third[0].Version != 1 || third[0].BeforePresent {
		t.Fatalf("最早版本不应再有写入前取值: %+v", third)
	}
	if out := historyPage(events, 9, 2); out == nil || len(out) != 0 {
		t.Fatalf("越界页应返回空切片: %#v", out)
	}
	all := historyPage(events, 0, 0)
	if len(all) != 5 || all[0].Version != 5 || all[4].Version != 1 {
		t.Fatalf("默认分页应返回全部历史: %+v", all)
	}
}

// 校验字段来源解析忽略人工修改，只返回最近一次数据源导入来源。
func TestLatestImportOriginFindsLastSourceWrite(t *testing.T) {
	events := []HistoryEvent{
		{Source: Origin{Kind: "import", SourceID: "s1", SourceName: "源一"}},
		{Source: Origin{Kind: "manual"}},
		{Source: Origin{Kind: "import", SourceID: "s2", SourceName: "源二"}},
		{Source: Origin{Kind: "manual"}},
	}
	origin := latestImportOrigin(events)
	if origin == nil || origin.SourceID != "s2" || origin.SourceName != "源二" {
		t.Fatalf("应取最近一次导入来源: %+v", origin)
	}
	if latestImportOrigin([]HistoryEvent{{Source: Origin{Kind: "manual"}}}) != nil {
		t.Fatal("仅人工记录应返回 nil")
	}
	if latestImportOrigin(nil) != nil {
		t.Fatal("空历史应返回 nil")
	}
}

// 校验主体字段定义清洗会去除首尾空白并拒绝重复键或非法类型。
func TestNormalizeSubjectFieldsCleansAndRejects(t *testing.T) {
	cleaned, err := normalizeSubjectFields([]SubjectFieldSchema{
		{Key: " name ", Label: " 姓名 ", Type: "text", Fixed: true, Masked: true},
		{Key: "phone", Label: "手机", Type: "text"},
	})
	if err != nil {
		t.Fatalf("合法字段定义不应报错: %v", err)
	}
	if len(cleaned) != 2 || cleaned[0].Key != "name" || cleaned[0].Label != "姓名" || !cleaned[0].Fixed || !cleaned[0].Masked {
		t.Fatalf("字段清洗结果不对: %+v", cleaned)
	}
	if _, err = normalizeSubjectFields([]SubjectFieldSchema{{Key: "name", Label: "一", Type: "text"}, {Key: "name", Label: "二", Type: "text"}}); err == nil || !strings.Contains(err.Error(), "重复") {
		t.Fatalf("重复业务键应报错: %v", err)
	}
	if _, err = normalizeSubjectFields([]SubjectFieldSchema{{Key: "  ", Label: "空", Type: "text"}}); err == nil || !strings.Contains(err.Error(), "缺少有效业务键") {
		t.Fatalf("空业务键应报错: %v", err)
	}
	if _, err = normalizeSubjectFields([]SubjectFieldSchema{{Key: "name", Label: "名", Type: "blob"}}); err == nil || !strings.Contains(err.Error(), "类型无效") {
		t.Fatalf("非法类型应报错: %v", err)
	}
}

// 校验档案来源统计只记录带数据源 ID 的导入事件，不把人工编辑算作建档来源。
func TestSubjectRecordOriginSourcesOnlyCountsImports(t *testing.T) {
	history := subjectHistory{
		"name": {
			{Source: Origin{Kind: "import", SourceID: "s1"}},
			{Source: Origin{Kind: "manual"}},
			{Source: Origin{Kind: "import"}},
		},
		"phone": {
			{Source: Origin{Kind: "import", SourceID: "s2"}},
		},
	}
	sources := subjectRecordOriginSources(history)
	if len(sources) != 2 || !sources["s1"] || !sources["s2"] {
		t.Fatalf("建档来源统计错误: %#v", sources)
	}
}

// 校验关联原因里的匹配值超过 24 个字符才截断并去除首尾空白。
func TestShortenReasonValueTruncatesByRunes(t *testing.T) {
	if got := shortenReasonValue("  abcdefghijklmnopqrstuvwx  "); got != "abcdefghijklmnopqrstuvwx" {
		t.Fatalf("24 个字符不应截断: %q", got)
	}
	chinese := strings.Repeat("张", 25)
	if got := shortenReasonValue(chinese); got != strings.Repeat("张", 24)+"…" {
		t.Fatalf("超长中文应按字符截断: %q", got)
	}
	if got := shortenReasonValue("   "); got != "" {
		t.Fatalf("空白应返回空串: %q", got)
	}
}
