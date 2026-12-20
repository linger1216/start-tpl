// Package webui 把构建后的前端静态资源嵌入 Go 二进制并提供 SPA 回退。
package webui

import (
	"embed"
	"io/fs"
	"mime"
	"path"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
)

//go:embed all:assets
var embedded embed.FS

// Register 注册静态资源与 SPA 回退；/api/** 仍由后端 API 路由优先处理。
func Register(s *ghttp.Server) {
	s.BindHandler("GET:/*", serve)
	s.BindHandler("HEAD:/*", serve)
}

func serve(r *ghttp.Request) {
	urlPath := strings.TrimPrefix(r.URL.Path, "/")
	if urlPath == "" {
		urlPath = "index.html"
	}
	if strings.HasPrefix(urlPath, "api/") {
		r.Response.WriteStatus(404)
		return
	}
	if data, err := fs.ReadFile(embedded, path.Join("assets", urlPath)); err == nil {
		contentType := mime.TypeByExtension(path.Ext(urlPath))
		if contentType != "" {
			r.Response.Header().Set("Content-Type", contentType)
		}
		if strings.HasPrefix(urlPath, "assets/") {
			r.Response.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		r.Response.Write(data)
		return
	}
	if path.Ext(urlPath) != "" {
		r.Response.WriteStatus(404)
		return
	}
	index, err := fs.ReadFile(embedded, "assets/index.html")
	if err != nil {
		r.Response.WriteHeader(503)
		r.Response.Write("前端资源尚未构建（请先执行 pnpm build），开发环境请访问 Vite 端口")
		return
	}
	r.Response.Header().Set("Content-Type", "text/html; charset=utf-8")
	r.Response.Write(index)
}
