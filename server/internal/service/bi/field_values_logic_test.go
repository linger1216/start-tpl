package bi

import (
	"testing"
)

func TestNormalizeFieldValuesLimit(t *testing.T) {
	cases := []struct {
		limit     int
		want      int
		wantError bool
	}{
		{0, 100, false},
		{1, 1, false},
		{200, 200, false},
		{-1, 0, true},
		{201, 0, true},
	}
	for _, testCase := range cases {
		got, err := normalizeFieldValuesLimit(testCase.limit)
		if testCase.wantError {
			if err == nil || err.Error() != "limit 必须在 1-200 之间" {
				t.Fatalf("limit=%d 应报范围错误: %v", testCase.limit, err)
			}
			continue
		}
		if err != nil || got != testCase.want {
			t.Fatalf("normalizeFieldValuesLimit(%d)=%d,%v want %d", testCase.limit, got, err, testCase.want)
		}
	}
}

func TestNormalizeFieldValuesField(t *testing.T) {
	cases := map[string]string{
		" amount ":        "amount",
		"main.amount":     "amount",
		"MAIN.amount":     "amount",
		" main.  amount ": "amount",
	}
	for input, want := range cases {
		got, err := normalizeFieldValuesField(input)
		if err != nil || got != want {
			t.Fatalf("normalizeFieldValuesField(%q)=%q,%v want %q", input, got, err, want)
		}
	}
	for _, invalid := range []string{"", "   "} {
		if _, err := normalizeFieldValuesField(invalid); err == nil || err.Error() != "字段不能为空" {
			t.Fatalf("空字段 %q 应报错: %v", invalid, err)
		}
	}
}

func TestFieldValuesSQLShape(t *testing.T) {
	sqlText := fieldValuesSQL("`main`.`region`", "`orders` AS main", "`main`.`region` IS NOT NULL", 5)
	want := "SELECT `main`.`region` AS value_text, COUNT(*) AS cnt\n" +
		"FROM `orders` AS main\n" +
		"WHERE `main`.`region` IS NOT NULL\n" +
		"GROUP BY `main`.`region`\n" +
		"ORDER BY COUNT(*) DESC\n" +
		"LIMIT 6"
	if sqlText != want {
		t.Fatalf("字段值 SQL 不符:\n got=%s\nwant=%s", sqlText, want)
	}
}

func TestFieldValuesFromQueryRows(t *testing.T) {
	columns := []string{"CNT", " value_text "}
	rows := [][]any{
		{"2", "a"},
		{[]byte("3"), []byte("b")},
		{"1", ""},
		{"9"},
		{nil, "c"},
	}
	result := fieldValuesFromQueryRows(columns, rows, 3)
	wantValues := []struct {
		Value string
		Count int
	}{{"a", 2}, {"b", 3}, {"c", 0}}
	if result.Truncated || len(result.Values) != len(wantValues) {
		t.Fatalf("字段值结果数量不符: %+v", result)
	}
	for index, want := range wantValues {
		if result.Values[index].Value != want.Value || result.Values[index].Count != want.Count {
			t.Fatalf("第 %d 项不符: %+v", index, result.Values[index])
		}
	}

	truncated := fieldValuesFromQueryRows(columns, rows, 2)
	if !truncated.Truncated || len(truncated.Values) != 2 || truncated.Values[1].Value != "b" {
		t.Fatalf("超限结果应截断并标记: %+v", truncated)
	}

	empty := fieldValuesFromQueryRows(columns, nil, 10)
	if empty.Truncated || empty.Values == nil || len(empty.Values) != 0 {
		t.Fatalf("空结果应返回非 nil 空切片: %+v", empty)
	}

	defaultIndexed := fieldValuesFromQueryRows([]string{"value", "count"}, [][]any{{"x", 5}}, 10)
	if len(defaultIndexed.Values) != 1 || defaultIndexed.Values[0].Value != "x" || defaultIndexed.Values[0].Count != 5 {
		t.Fatalf("默认列顺序解析不符: %+v", defaultIndexed.Values)
	}
}
