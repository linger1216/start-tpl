package datasystem

import "testing"

func TestPreviewLimit(t *testing.T) {
	cases := []struct{ in, want int }{
		{0, previewDefaultLimit},
		{-3, previewDefaultLimit},
		{7, 7},
		{previewMaxLimit + 1, previewMaxLimit},
	}
	for _, c := range cases {
		if got := previewLimit(c.in); got != c.want {
			t.Fatalf("previewLimit(%d) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestSourceHasColumn(t *testing.T) {
	config := SourceConfig{Fields: []SourceField{{Key: "xing_ming", Header: "姓名"}}}
	if !sourceHasColumn(config, "xing_ming") {
		t.Fatal("已有字段应判定为存在")
	}
	if sourceHasColumn(config, "xing_ming_gui_fan") {
		t.Fatal("派生键不是源字段")
	}
	if sourceHasColumn(SourceConfig{}, "") {
		t.Fatal("空配置里不应有字段")
	}
}
