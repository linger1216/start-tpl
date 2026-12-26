package databureau

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func resetDataBureauEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATA_BUREAU_PREVIEW_URL", "")
	t.Setenv("DATA_BUREAU_PLAY_BASE_URL", "")
	t.Setenv("DATA_BUREAU_RESOURCES", "")
}

func TestLoadConfigValidation(t *testing.T) {
	t.Run("默认配置", func(t *testing.T) {
		resetDataBureauEnv(t)
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("默认配置应合法: %v", err)
		}
		if cfg.previewURL != defaultPreviewURL || cfg.playBaseURL != defaultPlayBaseURL {
			t.Fatalf("默认地址不符: %+v", cfg)
		}
		if len(cfg.resources) != 0 || len(cfg.resourceIds) != 0 {
			t.Fatalf("默认无资源: %+v", cfg)
		}
	})

	t.Run("非法预览地址", func(t *testing.T) {
		resetDataBureauEnv(t)
		t.Setenv("DATA_BUREAU_PREVIEW_URL", "ftp://host/path")
		_, err := loadConfig()
		if err == nil || !strings.Contains(err.Error(), "DATA_BUREAU_PREVIEW_URL") || !strings.Contains(err.Error(), "合法地址") {
			t.Fatalf("非法预览地址应报错: %v", err)
		}
	})

	t.Run("非法播放前缀", func(t *testing.T) {
		resetDataBureauEnv(t)
		t.Setenv("DATA_BUREAU_PLAY_BASE_URL", "not a url")
		_, err := loadConfig()
		if err == nil || !strings.Contains(err.Error(), "DATA_BUREAU_PLAY_BASE_URL") {
			t.Fatalf("非法播放前缀应报错: %v", err)
		}
	})

	t.Run("非法资源项", func(t *testing.T) {
		for _, raw := range []string{"坏项", "A:", ":1", " :1001 "} {
			resetDataBureauEnv(t)
			t.Setenv("DATA_BUREAU_RESOURCES", raw)
			if _, err := loadConfig(); err == nil {
				t.Fatalf("非法资源项 %q 应报错", raw)
			}
		}
	})

	t.Run("重复编号", func(t *testing.T) {
		resetDataBureauEnv(t)
		t.Setenv("DATA_BUREAU_RESOURCES", "A:1001,B:1001")
		if _, err := loadConfig(); err == nil || !strings.Contains(err.Error(), "重复") {
			t.Fatalf("重复编号应报错: %v", err)
		}
	})

	t.Run("空项跳过与去空白", func(t *testing.T) {
		resetDataBureauEnv(t)
		t.Setenv("DATA_BUREAU_RESOURCES", " , A : 1001 , , B:1002 ")
		cfg, err := loadConfig()
		if err != nil {
			t.Fatalf("空项应跳过: %v", err)
		}
		if len(cfg.resources) != 2 || cfg.resources[0] != (Resource{Id: "1001", Name: "A"}) ||
			cfg.resources[1] != (Resource{Id: "1002", Name: "B"}) {
			t.Fatalf("资源解析不符: %+v", cfg.resources)
		}
		if !cfg.resourceIds["1001"] || !cfg.resourceIds["1002"] || cfg.resourceIds["A"] {
			t.Fatalf("资源索引不符: %+v", cfg.resourceIds)
		}
	})
}

func TestPreviewURLResponseErrors(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		body       string
		wantURL    string
		wantErrSub string
	}{
		{
			name: "HTTP错误", status: http.StatusInternalServerError, body: "oops",
			wantErrSub: "HTTP 500",
		},
		{
			name: "非JSON响应", status: http.StatusOK, body: "oops",
			wantErrSub: "非 JSON",
		},
		{
			name: "业务码错误", status: http.StatusOK,
			body:       `{"code":7,"msg":"bad request","datas":{}}`,
			wantErrSub: "数据局取流失败: bad request",
		},
		{
			name: "业务码无文案", status: http.StatusOK,
			body:       `{"code":7,"msg":"   ","datas":{}}`,
			wantErrSub: "code=7",
		},
		{
			name: "缺少播放地址", status: http.StatusOK,
			body:       `{"code":0,"msg":"ok","datas":{}}`,
			wantErrSub: "未返回播放地址",
		},
		{
			name: "空播放地址", status: http.StatusOK,
			body:       `{"code":0,"msg":"ok","datas":{"1001":"   "}}`,
			wantErrSub: "未返回播放地址",
		},
		{
			name: "绝对播放地址", status: http.StatusOK,
			body:    `{"code":0,"msg":"ok","datas":{"1001":" https://cdn.example/live.m3u8 "}}`,
			wantURL: "https://cdn.example/live.m3u8",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			resetDataBureauEnv(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(testCase.status)
				_, _ = w.Write([]byte(testCase.body))
			}))
			defer server.Close()
			t.Setenv("DATA_BUREAU_PREVIEW_URL", server.URL+"/preview_url")
			t.Setenv("DATA_BUREAU_PLAY_BASE_URL", "https://gateway.example/play/")
			t.Setenv("DATA_BUREAU_RESOURCES", "A:1001")

			got, err := PreviewURL(context.Background(), "1001")
			if testCase.wantErrSub != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErrSub) {
					t.Fatalf("期望错误包含 %q, 实际 url=%q err=%v", testCase.wantErrSub, got, err)
				}
				return
			}
			if err != nil || got != testCase.wantURL {
				t.Fatalf("PreviewURL=%q err=%v, want %q", got, err, testCase.wantURL)
			}
		})
	}
}
