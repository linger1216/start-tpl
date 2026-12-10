package datasystem

import "testing"

func TestRowIngestOutcome(t *testing.T) {
	cases := []struct {
		name        string
		state       rowIngest
		hasPipeline bool
		wantStatus  string
		wantReason  string
	}{
		{"写入成功", rowIngest{Written: 2}, true, ingestDone, ""},
		{"部分字段跳过", rowIngest{Written: 2, Notes: []Issue{{Code: "empty_input", Row: 1}}}, true, ingestPartial, "no_value"},
		{"未匹配档案", rowIngest{Notes: []Issue{{Code: "subject_not_found", Row: 1}}}, true, ingestSkipped, "no_match"},
		{"值无变化", rowIngest{Notes: []Issue{{Code: "same_value", Row: 1}}}, true, ingestDone, ""},
		{"没有治理", rowIngest{}, false, ingestPending, "no_config"},
		{"执行出错", rowIngest{Failed: "算子失败"}, true, ingestFailed, "run_error"},
		{"写入但管线出错", rowIngest{Written: 1, Failed: "算子失败"}, true, ingestPartial, "run_error"},
	}
	for _, tc := range cases {
		status, reason, _ := tc.state.outcome(tc.hasPipeline)
		if status != tc.wantStatus || reason != tc.wantReason {
			t.Errorf("%s: got (%s,%s), want (%s,%s)", tc.name, status, reason, tc.wantStatus, tc.wantReason)
		}
	}
}
