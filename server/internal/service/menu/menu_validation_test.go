package menu

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

func menuTextPtr(value string) *string {
	return &value
}

// TestMenuNormalizePerm 验证菜单权限标识的空白归一、长度与格式校验
func TestMenuNormalizePerm(t *testing.T) {
	if got, err := normalizeMenuPerm(nil); err != nil || got != nil {
		t.Fatalf("nil 权限标识应归一为 nil: %v %v", got, err)
	}
	for _, raw := range []string{"", "   ", "\t\n"} {
		got, err := normalizeMenuPerm(menuTextPtr(raw))
		if err != nil || got != nil {
			t.Fatalf("空白权限标识 %q 应归一为 nil: %v %v", raw, got, err)
		}
	}

	valid := map[string]string{
		" sys:menu:add ":       "sys:menu:add",
		"sys:*:*":              "sys:*:*",
		"*:*:*":                "*:*:*",
		"sys_user:role_1:edit": "sys_user:role_1:edit",
		"sys:" + strings.Repeat("a", 55) + ":edit": "sys:" + strings.Repeat("a", 55) + ":edit",
	}
	for raw, want := range valid {
		got, err := normalizeMenuPerm(menuTextPtr(raw))
		if err != nil || got == nil || *got != want {
			t.Fatalf("合法权限标识 %q 归一结果不正确: %v %v", raw, got, err)
		}
	}

	invalid := []string{
		"sys:menu",
		"Sys:Menu:Add",
		"sys:menu:add:extra",
		"sys:menu-add:edit",
		"sys::add",
		"sys:" + strings.Repeat("a", 56) + ":edit",
	}
	for _, raw := range invalid {
		if _, err := normalizeMenuPerm(menuTextPtr(raw)); err == nil {
			t.Fatalf("非法权限标识 %q 应被拒绝", raw)
		} else if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
			t.Fatalf("非法权限标识 %q 应返回 400,得到 %v", raw, err)
		}
	}
}

// TestMenuValidateFields 验证菜单字段校验与按钮必须配置权限标识的规则
func TestMenuValidateFields(t *testing.T) {
	longName := strings.Repeat("名", 128)
	longPath := "/" + strings.Repeat("p", 254)
	cases := []struct {
		label    string
		name     string
		path     string
		menuType int
		perm     *string
		wantName string
		wantPath string
		wantPerm *string
		wantErr  bool
		wantMsg  string
	}{
		{label: "目录字段归一", name: " 目录 ", path: " /dir ", menuType: 1, wantName: "目录", wantPath: "/dir"},
		{label: "空白权限归一", name: "页面", path: "/page", menuType: 2, perm: menuTextPtr("   "), wantName: "页面", wantPath: "/page"},
		{label: "页面权限保留", name: "页面", path: "/page", menuType: 2, perm: menuTextPtr(" sys:menu:add "), wantName: "页面", wantPath: "/page", wantPerm: menuTextPtr("sys:menu:add")},
		{label: "边界长度", name: longName, path: longPath, menuType: 2, wantName: longName, wantPath: longPath},
		{label: "按钮缺少权限", name: "按钮", path: "#perm/btn", menuType: 3, wantErr: true, wantMsg: "按钮必须填写权限标识"},
		{label: "按钮空白权限", name: "按钮", path: "#perm/btn", menuType: 3, perm: menuTextPtr("  "), wantErr: true, wantMsg: "按钮必须填写权限标识"},
		{label: "按钮合法权限", name: "按钮", path: "#perm/btn", menuType: 3, perm: menuTextPtr("sys:menu:add"), wantName: "按钮", wantPath: "#perm/btn", wantPerm: menuTextPtr("sys:menu:add")},
		{label: "空名称", name: "   ", path: "/x", menuType: 1, wantErr: true},
		{label: "名称超长", name: strings.Repeat("名", 129), path: "/x", menuType: 1, wantErr: true},
		{label: "空路径", name: "目录", path: "  ", menuType: 1, wantErr: true},
		{label: "路径超长", name: "目录", path: "/" + strings.Repeat("p", 255), menuType: 1, wantErr: true},
		{label: "类型为零", name: "目录", path: "/x", menuType: 0, wantErr: true},
		{label: "类型越界", name: "目录", path: "/x", menuType: 4, wantErr: true},
		{label: "权限格式非法", name: "页面", path: "/x", menuType: 2, perm: menuTextPtr("sys:menu"), wantErr: true},
	}
	for _, c := range cases {
		gotName, gotPath, gotPerm, err := validateMenuFields(c.name, c.path, c.menuType, c.perm)
		if c.wantErr {
			if err == nil {
				t.Fatalf("%s: 预期返回错误", c.label)
			}
			if gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
				t.Fatalf("%s: 预期 400,得到 %v", c.label, err)
			}
			if c.wantMsg != "" && !strings.Contains(err.Error(), c.wantMsg) {
				t.Fatalf("%s: 错误文案应包含 %q,得到 %v", c.label, c.wantMsg, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: 不应返回错误: %v", c.label, err)
		}
		if gotName != c.wantName || gotPath != c.wantPath {
			t.Fatalf("%s: 归一结果 name=%q path=%q, want %q %q", c.label, gotName, gotPath, c.wantName, c.wantPath)
		}
		if c.wantPerm == nil {
			if gotPerm != nil {
				t.Fatalf("%s: 预期 perm 为 nil,得到 %q", c.label, *gotPerm)
			}
		} else if gotPerm == nil || *gotPerm != *c.wantPerm {
			t.Fatalf("%s: perm=%v, want %q", c.label, gotPerm, *c.wantPerm)
		}
	}
}
