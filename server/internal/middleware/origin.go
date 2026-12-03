package middleware

import (
	"net/url"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"stacktpl/server/internal/consts"
)

// Origin 校验写请求的 Origin/Referer,防 CSRF。
//
// 放行规则(满足任一):
//   - 浏览器声明 `Sec-Fetch-Site: same-origin`(portless / 同源代理下最常见);
//   - Origin 与请求的协议、主机及端口相同;
//   - `PUBLIC_ORIGIN` 白名单,支持 `https://*.example.com` 形式的单段通配。
func Origin(allowed []string) ghttp.HandlerFunc {
	patterns := make(map[string]struct{}, len(allowed))
	for _, item := range allowed {
		if item = strings.TrimRight(strings.TrimSpace(item), "/"); item != "" {
			patterns[item] = struct{}{}
		}
	}
	return func(r *ghttp.Request) {
		switch r.Method {
		case "GET", "HEAD", "OPTIONS":
			r.Middleware.Next()
			return
		}
		if strings.EqualFold(r.GetHeader("Sec-Fetch-Site"), "same-origin") {
			r.Middleware.Next()
			return
		}
		origin := r.GetHeader("Origin")
		if origin == "" {
			origin = r.GetHeader("Referer")
		}
		scheme := "http"
		if r.TLS != nil || strings.EqualFold(r.GetHeader("X-Forwarded-Proto"), "https") {
			scheme = "https"
		}
		if origin != "" && !allowedOrigin(origin, scheme+"://"+r.Host, patterns) {
			r.Response.WriteHeader(403)
			r.Response.WriteJson(g.Map{
				"code":    consts.CodeForbidden.Code(),
				"message": "请求来源不被允许",
				"data":    nil,
			})
			return
		}
		r.Middleware.Next()
	}
}

func allowedOrigin(origin, requestOrigin string, patterns map[string]struct{}) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return false
	}
	request, err := url.Parse(requestOrigin)
	if err == nil && strings.EqualFold(u.Scheme, request.Scheme) && strings.EqualFold(u.Host, request.Host) {
		return true
	}
	for pattern := range patterns {
		p, err := url.Parse(pattern)
		if err != nil || p.Host == "" || !strings.EqualFold(p.Scheme, u.Scheme) || p.Port() != u.Port() {
			continue
		}
		if matchHost(strings.ToLower(p.Hostname()), strings.ToLower(u.Hostname())) {
			return true
		}
	}
	return false
}

// matchHost 支持单段通配:`*.localhost` 匹配 `a.localhost`,不匹配 `a.b.localhost`。
func matchHost(pattern, host string) bool {
	if pattern == host {
		return true
	}
	if !strings.HasPrefix(pattern, "*.") {
		return false
	}
	suffix := pattern[1:]
	if !strings.HasSuffix(host, suffix) {
		return false
	}
	prefix := strings.TrimSuffix(host, suffix)
	return prefix != "" && !strings.Contains(prefix, ".")
}
