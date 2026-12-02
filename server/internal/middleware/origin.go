package middleware

import (
	"net/url"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"stacktpl/server/internal/consts"
)

// Origin 校验写请求的 Origin/Referer,防 CSRF。
// allowed 是显式放行的源(如 https://admin.example.com);同源请求自动放行。
func Origin(allowed []string) ghttp.HandlerFunc {
	set := make(map[string]struct{}, len(allowed))
	for _, item := range allowed {
		if item = strings.TrimRight(strings.TrimSpace(item), "/"); item != "" {
			set[item] = struct{}{}
		}
	}
	return func(r *ghttp.Request) {
		switch r.Method {
		case "GET", "HEAD", "OPTIONS":
			r.Middleware.Next()
			return
		}
		origin := r.GetHeader("Origin")
		if origin == "" {
			origin = r.GetHeader("Referer")
		}
		if origin != "" && !allowedOrigin(origin, r.Host, set) {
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

func allowedOrigin(origin, host string, allowed map[string]struct{}) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(u.Host, host) {
		return true
	}
	if _, ok := allowed[strings.TrimRight(origin, "/")]; ok {
		return true
	}
	_, ok := allowed[u.Scheme+"://"+u.Host]
	return ok
}
