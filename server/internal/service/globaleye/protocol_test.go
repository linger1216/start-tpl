package globaleye

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientProtocol(t *testing.T) {
	var treeCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case authPath:
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if _, ok := body["signature"]; !ok {
				_, _ = w.Write([]byte(`{"result":0,"data":{"realm":"realm","randomKey":"random","encryptType":"0"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"result":0,"data":{"token":"test-token"}}`))
		case deviceTreePath:
			treeCalls++
			if r.Header.Get("X-Subject-Token") != "test-token" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			id := r.URL.Query().Get("id")
			typeCode := r.URL.Query().Get("typeCode")
			switch {
			case id == "" && typeCode == "01":
				_, _ = w.Write([]byte(`{"result":0,"data":{"results":[{"id":"org-1","nodeType":1,"name":"总部"}]}}`))
			case id == "org-1" && typeCode == "01":
				_, _ = w.Write([]byte(`{"result":0,"data":{"results":[{"id":"dev-1","deviceCode":"dev-1","nodeType":2,"orgCode":"org-1","deviceName":"设备"}]}}`))
			case id == "org-1" && typeCode == "01;1;ALL":
				_, _ = w.Write([]byte(`{"result":0,"data":{"results":[{"channelId":"ch-1","nodeType":3,"deviceId":"dev-1","channelName":"通道","isOnline":1}]}}`))
			default:
				_, _ = w.Write([]byte(`{"result":0,"data":{"results":[]}}`))
			}
		case realMonitorPath:
			scheme := r.URL.Query().Get("scheme")
			if scheme != "HLS_HTTPS" && scheme != "HLS" {
				t.Errorf("取流 scheme = %q", scheme)
			}
			_, _ = w.Write([]byte(`{"result":0,"data":{"url":"https://media.example/ch-1.m3u8"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := &Client{
		cfg:  Config{Base: server.URL, Username: "user", Password: "pass"},
		http: server.Client(),
	}
	tree, err := client.Tree(context.Background(), false)
	if err != nil {
		t.Fatalf("Tree: %v", err)
	}
	if len(tree) != 1 || tree[0].Id != "org-1" || len(tree[0].Children) != 1 {
		t.Fatalf("树不正确: %+v", tree)
	}
	device := tree[0].Children[0]
	if device.Id != "dev-1" || device.Depth != 1 || len(device.Children) != 1 {
		t.Fatalf("设备节点不正确: %+v", device)
	}
	if channel := device.Children[0]; channel.Id != "ch-1" || channel.Depth != 2 || channel.Online == nil || !*channel.Online {
		t.Fatalf("通道节点不正确: %+v", channel)
	}
	// 第二次应命中缓存。
	before := treeCalls
	if _, err = client.Tree(context.Background(), false); err != nil {
		t.Fatalf("Tree cache: %v", err)
	}
	if treeCalls != before {
		t.Fatal("第二次 Tree 不应重新请求平台")
	}
	for _, scheme := range []string{"", "HLS_HTTPS", "HLS"} {
		stream, err := client.StreamURL(context.Background(), "ch-1", scheme)
		if err != nil {
			t.Fatalf("StreamURL(%q): %v", scheme, err)
		}
		if stream.URL != "https://media.example/ch-1.m3u8" {
			t.Fatalf("取流地址不正确: %+v", stream)
		}
	}
	if _, err := client.StreamURL(context.Background(), "ch-1", "RTMP"); err == nil {
		t.Fatal("不支持的协议应报错")
	}
}

func TestInterpretErrors(t *testing.T) {
	if _, err := interpret([]byte("not json")); err == nil {
		t.Fatal("非 JSON 应失败")
	}
	if _, err := interpret([]byte(`{"result":1,"msg":"bad"}`)); err == nil || !strings.Contains(err.Error(), "bad") {
		t.Fatalf("result 非零应失败: %v", err)
	}
	if _, err := interpret([]byte(`{"result":0,"data":{"code":401,"message":"expired"}}`)); err == nil {
		t.Fatal("401 data 应失败")
	}
}

func TestReadConfigValidation(t *testing.T) {
	t.Setenv("GLOBALEYE_URL", "")
	t.Setenv("GLOBALEYE_ACCOUNTS", "")
	t.Setenv("GLOBALEYE_USERNAME", "")
	t.Setenv("GLOBALEYE_PASSWORD", "")
	if _, err := readConfigs(); err == nil {
		t.Fatal("缺配置应失败")
	}
	t.Setenv("GLOBALEYE_URL", "not-a-url")
	t.Setenv("GLOBALEYE_USERNAME", "u")
	t.Setenv("GLOBALEYE_PASSWORD", "p")
	if _, err := readConfigs(); err == nil {
		t.Fatal("非法 URL 应失败")
	}
}

func TestReadConfigsAccounts(t *testing.T) {
	t.Setenv("GLOBALEYE_URL", "https://platform.example:8282/path")
	t.Setenv("GLOBALEYE_ACCOUNTS", "a:pass@1, b:pass2 ")
	t.Setenv("GLOBALEYE_USERNAME", "ignored")
	t.Setenv("GLOBALEYE_PASSWORD", "ignored")
	got, err := readConfigs()
	if err != nil {
		t.Fatalf("readConfigs: %v", err)
	}
	if len(got) != 2 || got[0].Username != "a" || got[0].Password != "pass@1" ||
		got[1].Username != "b" || got[1].Password != "pass2" || got[0].Base != "https://platform.example:8282" {
		t.Fatalf("账户配置不正确: %+v", got)
	}
	t.Setenv("GLOBALEYE_ACCOUNTS", "a:1,a:2")
	if _, err := readConfigs(); err == nil {
		t.Fatal("重复用户名应失败")
	}
	t.Setenv("GLOBALEYE_ACCOUNTS", "bad-entry")
	if _, err := readConfigs(); err == nil {
		t.Fatal("非法账户项应失败")
	}
}
