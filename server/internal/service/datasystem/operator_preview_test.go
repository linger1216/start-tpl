package datasystem

import "testing"

func TestPreviewOperatorRunsSamples(t *testing.T) {
	trimSamples, err := PreviewOperator("trim", []map[string]string{{"value": " 张三 "}}, nil)
	if err != nil || len(trimSamples) != 1 || trimSamples[0].Outputs["value"] != "张三" {
		t.Fatalf("trim preview: %+v err=%v", trimSamples, err)
	}
	// 默认分隔符是空格。
	split, err := PreviewOperator("split_contact", []map[string]string{{"value": "李四 138 0013 8000"}}, nil)
	if err != nil || split[0].Outputs["name"] != "李四" || split[0].Outputs["phone"] != "13800138000" {
		t.Fatalf("split preview: %+v err=%v", split, err)
	}
	// 自定义分隔符。
	custom, err := PreviewOperator("split_contact", []map[string]string{{"value": "王五,13900000000"}}, map[string]string{"separator": ","})
	if err != nil || custom[0].Outputs["name"] != "王五" || custom[0].Outputs["phone"] != "13900000000" {
		t.Fatalf("custom separator preview: %+v err=%v", custom, err)
	}
	// 括号写法在分隔符找不到时仍兼容。
	bracket, err := PreviewOperator("split_contact", []map[string]string{{"value": "赵六（13700000000）"}}, nil)
	if err != nil || bracket[0].Outputs["name"] != "赵六" {
		t.Fatalf("bracket fallback preview: %+v err=%v", bracket, err)
	}
	bad, err := PreviewOperator("split_contact", []map[string]string{{"value": "无手机号"}}, nil)
	if err != nil || bad[0].Error == "" || bad[0].Error == "字段" {
		t.Fatalf("split 失败应带错误(去掉字段前缀): %+v err=%v", bad, err)
	}
	date, err := PreviewOperator("normalize_date", []map[string]string{{"value": "2026-12-05"}}, nil)
	if err != nil || date[0].Outputs["value"] != "2026-12-05 00:00:00" {
		t.Fatalf("date preview: %+v err=%v", date, err)
	}
	dateTime, err := PreviewOperator("normalize_date", []map[string]string{{"value": "2026-12-05 13:04:05"}}, nil)
	if err != nil || dateTime[0].Outputs["value"] != "2026-12-05 13:04:05" {
		t.Fatalf("datetime preview: %+v err=%v", dateTime, err)
	}
	dateBad, err := PreviewOperator("normalize_date", []map[string]string{{"value": "不是日期"}}, nil)
	if err != nil || dateBad[0].Error == "" {
		t.Fatalf("日期不符格式应报错: %+v err=%v", dateBad, err)
	}
}

func TestPreviewOperatorUsesDefaultsAndRejectsUnknown(t *testing.T) {
	results, err := PreviewOperator("trim", nil, nil)
	if err != nil || len(results) == 0 {
		t.Fatalf("空样例应回落到注册项默认样例: %+v err=%v", results, err)
	}
	if _, err = PreviewOperator("nope", nil, nil); err == nil {
		t.Fatal("未知算子 ID 应报错")
	}
	if _, err = PreviewOperator("split_contact", nil, map[string]string{"nope": "x"}); err == nil {
		t.Fatal("未知参数应报错")
	}
}

func TestNormalizeDateRepairsSlashDateAfterTextClean(t *testing.T) {
	// 通用清洗会删掉空白:`2026/7/6 10:03:00.000` 变成 `2026/7/610:03:00.000`。
	got, err := normalizeDateLayout("2026/7/610:03:00.000", nil)
	if err != nil {
		t.Fatalf("normalize date: %v", err)
	}
	if got != "2026-07-06 10:03:00" {
		t.Fatalf("got %q", got)
	}
}
