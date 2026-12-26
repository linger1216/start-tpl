package storage

import (
	"testing"
	"time"
)

// TestObjectKeyEdgeCases 验证对象键在空扩展名、带点扩展名与空白扩展名下的规范化结果
func TestObjectKeyEdgeCases(t *testing.T) {
	at := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	if got := ObjectKey("", "id1", at); got != "2026/01/id1" {
		t.Fatalf("空扩展名对象键错误: %q", got)
	}
	if got := ObjectKey(".XLSX", "id2", at); got != "2026/01/id2.xlsx" {
		t.Fatalf("带点大写扩展名对象键错误: %q", got)
	}
	if got := ObjectKey("  ", "id3", at); got != "2026/01/id3" {
		t.Fatalf("空白扩展名对象键错误: %q", got)
	}
}

// TestBucketForAndIsPublicBucket 验证公开/私有桶映射与公开桶判定
func TestBucketForAndIsPublicBucket(t *testing.T) {
	cfg := Config{BucketPublic: "pub", BucketPrivate: "priv"}
	if cfg.BucketFor("public") != "pub" {
		t.Fatal("public 应映射公开桶")
	}
	if cfg.BucketFor("private") != "priv" || cfg.BucketFor("") != "priv" || cfg.BucketFor("other") != "priv" {
		t.Fatal("非 public 应映射私有桶")
	}
	if !cfg.IsPublicBucket("pub") || cfg.IsPublicBucket("priv") {
		t.Fatal("公开桶判定错误")
	}
}

// TestPublicURLOfFallback 验证未配置 PublicURL 时按 SSL 选择协议拼接公开桶直链
func TestPublicURLOfFallback(t *testing.T) {
	plain := Config{Endpoint: "minio.local", Port: 9000, BucketPublic: "pub", BucketPrivate: "priv"}
	if got := plain.PublicURLOf("pub", "2026/01/a b.png"); got != "http://minio.local:9000/pub/2026/01/a%20b.png" {
		t.Fatalf("默认 http 直链错误: %q", got)
	}
	secure := Config{Endpoint: "minio.local", Port: 9443, UseSSL: true, BucketPublic: "pub", PublicURL: "https://cdn.example/"}
	if got := secure.PublicURLOf("pub", "/2026/01/x y.png"); got != "https://cdn.example/pub/2026/01/x%20y.png" {
		t.Fatalf("配置 PublicURL 直链错误: %q", got)
	}
	if got := plain.PublicURLOf("priv", "x"); got != "" {
		t.Fatalf("私有桶不应返回直链: %q", got)
	}
}

// TestEscapeObjectKeySegments 验证对象键按路径段转义并去掉前导斜杠
func TestEscapeObjectKeySegments(t *testing.T) {
	cases := map[string]string{
		"/2026/12/a b.png": "2026/12/a%20b.png",
		"a//b":             "a/b",
		"dir/ file.txt":    "dir/%20file.txt",
	}
	for input, want := range cases {
		if got := escapeObjectKey(input); got != want {
			t.Fatalf("escapeObjectKey(%q)=%q, want %q", input, got, want)
		}
	}
}
