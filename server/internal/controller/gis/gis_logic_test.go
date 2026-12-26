package gis

import (
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

func TestParseGisId(t *testing.T) {
	id, err := parseId(" 42 ")
	if err != nil || id != 42 {
		t.Fatalf("合法 ID 解析不符: id=%d err=%v", id, err)
	}
	for _, invalid := range []string{"", "0", "-3", "abc", "1.5"} {
		_, err = parseId(invalid)
		if err == nil {
			t.Fatalf("非法 ID %q 应报错", invalid)
		}
		if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("非法 ID %q 应返回 400 业务码: %v", invalid, err)
		}
	}
}

func TestGisKindMapsCoverAllKinds(t *testing.T) {
	kinds := []string{"grids", "communities", "buildings", "pois", "villages"}
	if len(collectors) != len(kinds) || len(deleters) != len(kinds) {
		t.Fatalf("采集/删除映射数量不符: collectors=%d deleters=%d", len(collectors), len(deleters))
	}
	for _, kind := range kinds {
		if collectors[kind] == nil {
			t.Fatalf("采集映射缺少 %q", kind)
		}
		if deleters[kind] == nil {
			t.Fatalf("删除映射缺少 %q", kind)
		}
	}
}
