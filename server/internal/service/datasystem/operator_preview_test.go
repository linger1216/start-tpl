package datasystem

import "testing"

func TestPreviewOperatorRunsSamples(t *testing.T) {
	trimSamples, err := PreviewOperator("trim", []map[string]string{{"value": " 张三 "}})
	if err != nil || len(trimSamples) != 1 || trimSamples[0].Outputs["value"] != "张三" {
		t.Fatalf("trim preview: %+v err=%v", trimSamples, err)
	}
	split, err := PreviewOperator("split_contact", []map[string]string{{"value": "李四(138 0013 8000)"}})
	if err != nil || split[0].Outputs["name"] != "李四" || split[0].Outputs["phone"] != "13800138000" {
		t.Fatalf("split preview: %+v err=%v", split, err)
	}
	bad, err := PreviewOperator("split_contact", []map[string]string{{"value": "无手机号"}})
	if err != nil || bad[0].Error == "" || bad[0].Error == "字段" {
		t.Fatalf("split 失败应带错误(去掉字段前缀): %+v err=%v", bad, err)
	}
	date, err := PreviewOperator("normalize_date", []map[string]string{{"value": "2026-12-05"}})
	if err != nil || date[0].Outputs["value"] != "2026-12-05 00:00:00" {
		t.Fatalf("date preview: %+v err=%v", date, err)
	}
	dateTime, err := PreviewOperator("normalize_date", []map[string]string{{"value": "2026-12-05 13:04:05"}})
	if err != nil || dateTime[0].Outputs["value"] != "2026-12-05 13:04:05" {
		t.Fatalf("datetime preview: %+v err=%v", dateTime, err)
	}
	dateBad, err := PreviewOperator("normalize_date", []map[string]string{{"value": "不是日期"}})
	if err != nil || dateBad[0].Error == "" {
		t.Fatalf("日期不符格式应报错: %+v err=%v", dateBad, err)
	}
}

func TestPreviewOperatorUsesDefaultsAndRejectsUnknown(t *testing.T) {
	results, err := PreviewOperator("trim", nil)
	if err != nil || len(results) == 0 {
		t.Fatalf("空样例应回落到注册项默认样例: %+v err=%v", results, err)
	}
	if _, err = PreviewOperator("nope", nil); err == nil {
		t.Fatal("未知算子 ID 应报错")
	}
}
