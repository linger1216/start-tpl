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
