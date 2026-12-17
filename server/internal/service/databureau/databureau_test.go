package databureau

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResourcesParsing(t *testing.T) {
	t.Setenv("DATA_BUREAU_RESOURCES", "点位A:1001, 点位:B:1002 ")
	rows, err := Resources()
	if err != nil {
		t.Fatalf("Resources: %v", err)
	}
	if len(rows) != 2 || rows[0] != (Resource{Id: "1001", Name: "点位A"}) ||
		rows[1] != (Resource{Id: "1002", Name: "点位:B"}) {
		t.Fatalf("点位配置不正确: %+v", rows)
	}
	t.Setenv("DATA_BUREAU_RESOURCES", "坏项")
	if _, err := Resources(); err == nil {
		t.Fatal("非法配置应失败")
	}
	t.Setenv("DATA_BUREAU_RESOURCES", "A:1,A:1")
	if _, err := Resources(); err == nil {
		t.Fatal("重复编号应失败")
	}
}

func TestPreviewURL(t *testing.T) {
	var gotBody map[string][]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("请求方式或头不正确: %s %s", r.Method, r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("请求体解析失败: %v", err)
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","datas":{"1001":"/opend/openUrl/abc/live.m3u8"}}`))
	}))
	defer server.Close()

	t.Setenv("DATA_BUREAU_PREVIEW_URL", server.URL+"/preview_url")
	t.Setenv("DATA_BUREAU_PLAY_BASE_URL", "https://gateway.example/gpu/spgxpt-service/")
	t.Setenv("DATA_BUREAU_RESOURCES", "点位A:1001")
	streamURL, err := PreviewURL(context.Background(), "1001")
	if err != nil {
		t.Fatalf("PreviewURL: %v", err)
	}
	if streamURL != "https://gateway.example/gpu/spgxpt-service/opend/openUrl/abc/live.m3u8" {
		t.Fatalf("播放地址不正确: %s", streamURL)
	}
	if ids := gotBody["resourceIds"]; len(ids) != 1 || ids[0] != "1001" {
		t.Fatalf("resourceIds 不正确: %+v", gotBody)
	}
	if _, err := PreviewURL(context.Background(), "nope"); !errors.Is(err, ErrUnknownResource) {
		t.Fatalf("未知点位应返回 ErrUnknownResource: %v", err)
	}
}
