// Package perm 定义权限码的形状与比较规则。
package perm

import (
	"regexp"
	"strings"
)

// Format 是权限码形状:域:资源:动作,三段小写,整段可用 * 通配。
var Format = regexp.MustCompile(`^(?:[a-z][a-z0-9_]*|\*):(?:[a-z][a-z0-9_]*|\*):(?:[a-z][a-z0-9_]*|\*)$`)

// MatchPermission 逐段比较模式与权限码;段数必须一致。
func MatchPermission(pattern, code string) bool {
	p := strings.Split(pattern, ":")
	c := strings.Split(code, ":")
	if len(p) != len(c) {
		return false
	}
	for i, seg := range p {
		if seg != "*" && seg != c[i] {
			return false
		}
	}
	return true
}

// PagePermission 把菜单路径折算成页面合成码:/settings/logs → page:settings_logs:view。
func PagePermission(pathname string) string {
	key := strings.ToLower(pathname)
	key = strings.TrimPrefix(key, "/")
	key = regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(key, "_")
	if key == "" {
		key = "root"
	}
	return "page:" + key + ":view"
}
