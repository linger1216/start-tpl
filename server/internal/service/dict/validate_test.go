package dict

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

// 校验字典编码、名称与字典项规则会拒绝非法输入
func TestValidateDictRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		code  string
		label string
		items []Item
		want  int
	}{
		{name: "非法编码", code: "Bad-Code", label: "名称", want: consts.CodeBadRequest.Code()},
		{name: "编码超长", code: strings.Repeat("a", 65), label: "名称", want: consts.CodeBadRequest.Code()},
		{name: "空名称", code: "ok_code", label: "", want: consts.CodeBadRequest.Code()},
		{name: "名称超长", code: "ok_code", label: strings.Repeat("名", 33), want: consts.CodeBadRequest.Code()},
		{name: "空字典项", code: "ok_code", label: "名称", items: []Item{{Label: " ", Value: "a"}}, want: consts.CodeBadRequest.Code()},
		{name: "空取值", code: "ok_code", label: "名称", items: []Item{{Label: "甲", Value: " "}}, want: consts.CodeBadRequest.Code()},
		{name: "取值重复", code: "ok_code", label: "名称", items: []Item{{Label: "甲", Value: "a"}, {Label: "乙", Value: " a "}}, want: consts.CodeConflict.Code()},
		{name: "合法字典", code: "ok_code", label: "名称", items: []Item{{Label: "甲", Value: "a"}}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDict(tt.code, tt.label, tt.items)
			if tt.want == 0 {
				if err != nil {
					t.Fatalf("validateDict(%q, %q) 不应失败: %v", tt.code, tt.label, err)
				}
				return
			}
			if gerror.Code(err).Code() != tt.want {
				t.Fatalf("validateDict(%q, %q) 错误码应 %d,得到 %v", tt.code, tt.label, tt.want, err)
			}
		})
	}
	tooMany := make([]Item, 201)
	for index := range tooMany {
		tooMany[index] = Item{Label: "项", Value: string(rune('a' + index%26))}
	}
	if err := validateDict("ok_code", "名称", tooMany); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超过 200 项应 400,得到 %v", err)
	}
}

// 解析字典项 JSON 时损坏或空值返回空切片
func TestDecodeDictItemsHandlesMalformedJSON(t *testing.T) {
	if got := decodeItems(""); got == nil || len(got) != 0 {
		t.Fatalf("空串应返回空切片: %#v", got)
	}
	if got := decodeItems("null"); got == nil || len(got) != 0 {
		t.Fatalf("null 应返回空切片: %#v", got)
	}
	if got := decodeItems("{bad"); got == nil || len(got) != 0 {
		t.Fatalf("坏 JSON 应返回空切片: %#v", got)
	}
	got := decodeItems(`[{"label":"甲","value":"a"}]`)
	if len(got) != 1 || got[0].Label != "甲" || got[0].Value != "a" {
		t.Fatalf("正常 JSON 解析不正确: %#v", got)
	}
}

// 去重字典编码时忽略空值并保持首次出现顺序
func TestDedupeDictCodes(t *testing.T) {
	got := dedupe([]string{"b", "", "a", "b", "c", "a"})
	want := []string{"b", "a", "c"}
	if len(got) != len(want) {
		t.Fatalf("去重结果长度不符: %v", got)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("去重结果顺序不符: %v", got)
		}
	}
}
