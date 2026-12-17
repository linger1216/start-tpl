package datasystem

import "testing"

func TestRowArchiveOutcome(t *testing.T) {
	cases := []struct {
		name        string
		state       rowArchive
		hasPipeline bool
		wantStatus  string
		wantReason  string
	}{
		{"写入成功", rowArchive{Written: 2}, true, archiveDone, ""},
		{"部分字段跳过", rowArchive{Written: 2, Notes: []Issue{{Code: "empty_input", Row: 1}}}, true, archivePartial, "no_value"},
		{"未匹配档案", rowArchive{Notes: []Issue{{Code: "subject_not_found", Row: 1}}}, true, archiveSkipped, "no_match"},
		{"值无变化", rowArchive{Notes: []Issue{{Code: "same_value", Row: 1}}}, true, archiveDone, ""},
		{"没有治理", rowArchive{}, false, archivePending, "no_config"},
		{"执行出错", rowArchive{Failed: "算子失败"}, true, archiveFailed, "run_error"},
		{"写入但管线出错", rowArchive{Written: 1, Failed: "算子失败"}, true, archivePartial, "run_error"},
	}
	for _, tc := range cases {
		status, reason, _ := tc.state.outcome(tc.hasPipeline)
		if status != tc.wantStatus || reason != tc.wantReason {
			t.Errorf("%s: got (%s,%s), want (%s,%s)", tc.name, status, reason, tc.wantStatus, tc.wantReason)
		}
	}
}
