package tag

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

// 集合比较对同集合不同顺序返回真并拒绝缺失或多余元素
func TestSameSetComparesIDs(t *testing.T) {
	if !sameSet([]string{"a", "b"}, []string{"b", "a"}) {
		t.Fatal("同集合不同顺序应返回真")
	}
	if !sameSet(nil, nil) || !sameSet([]string{}, []string{}) {
		t.Fatal("空集合应相等")
	}
	if sameSet([]string{"a"}, []string{"a", "b"}) {
		t.Fatal("长度不同应返回假")
	}
	if sameSet([]string{"a", "b"}, []string{"a", "c"}) {
		t.Fatal("元素不同应返回假")
	}
}

// 标签名称校验拒绝空值与超长名称
func TestValidateTagLabelRules(t *testing.T) {
	if err := validateLabel(" 合法名称 "); err != nil {
		t.Fatalf("合法名称不应报错: %v", err)
	}
	if err := validateLabel(""); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空名称应 400,得到 %v", err)
	}
	if err := validateLabel(strings.Repeat("名", 33)); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超长名称应 400,得到 %v", err)
	}
	if err := validateLabel(strings.Repeat("名", 32)); err != nil {
		t.Fatalf("32 字名称应通过: %v", err)
	}
}
