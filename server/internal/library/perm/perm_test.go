package perm

import "testing"

func TestPagePermOf(t *testing.T) {
	cases := map[string]string{
		"/":                    "page:root:view",
		"/settings/logs":       "page:settings_logs:view",
		"/task-close/$taskId/": "page:task_close_taskid_:view",
		"/settings/data-scope": "page:settings_data_scope:view",
	}
	for path, want := range cases {
		if got := PagePermission(path); got != want {
			t.Fatalf("PagePermission(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestMatches(t *testing.T) {
	cases := []struct {
		pattern, code string
		want          bool
	}{
		{"sys:role:write", "sys:role:write", true},
		{"sys:role:*", "sys:role:write", true},
		{"sys:*:*", "sys:user:add", true},
		{"*:*:*", "page:settings_users:view", true},
		{"sys:role", "sys:role:write", false},
		{"sys:ro*", "sys:role:write", false},
		{"page:settings_users:view", "page:settings_logs:view", false},
	}
	for _, c := range cases {
		if got := MatchPermission(c.pattern, c.code); got != c.want {
			t.Fatalf("MatchPermission(%q,%q) = %v, want %v", c.pattern, c.code, got, c.want)
		}
	}
}

// TestPermissionFormatValidatesCodes 验证权限码形状正则接受三段小写格式并拒绝非法形状
func TestPermissionFormatValidatesCodes(t *testing.T) {
	valid := []string{
		"sys:user:add",
		"sys_user:role_1:edit",
		"sys:*:*",
		"*:*:*",
		"*:role:view",
		"page:settings_users:view",
	}
	for _, code := range valid {
		if !Format.MatchString(code) {
			t.Fatalf("合法权限码 %q 未通过格式校验", code)
		}
	}
	invalid := []string{
		"",
		"sys",
		"sys:user",
		"sys::add",
		"Sys:user:add",
		"sys:user-add:edit",
		"sys:user:add:extra",
		"sys:user:*x",
		"_sys:user:edit",
	}
	for _, code := range invalid {
		if Format.MatchString(code) {
			t.Fatalf("非法权限码 %q 不应通过格式校验", code)
		}
	}
}

// TestPagePermissionNormalizesPaths 验证页面路径归一为小写下划线并合成 view 权限码
func TestPagePermissionNormalizesPaths(t *testing.T) {
	cases := map[string]string{
		"":                     "page:root:view",
		"/":                    "page:root:view",
		"settings/logs":        "page:settings_logs:view",
		"/Settings/User-List/": "page:settings_user_list_:view",
		"/a//b.c":              "page:a_b_c:view",
	}
	for path, want := range cases {
		if got := PagePermission(path); got != want {
			t.Fatalf("PagePermission(%q) = %q, want %q", path, got, want)
		}
	}
}
