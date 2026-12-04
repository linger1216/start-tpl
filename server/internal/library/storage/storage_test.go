package storage

import (
	"testing"
	"time"
)

func TestFromEnvValidation(t *testing.T) {
	t.Setenv("MINIO_ENDPOINT", "")
	t.Setenv("MINIO_ACCESS_KEY", "")
	t.Setenv("MINIO_SECRET_KEY", "")
	if _, err := FromEnv(); err == nil {
		t.Fatal("缺配置应失败")
	}
	t.Setenv("MINIO_ENDPOINT", "127.0.0.1")
	t.Setenv("MINIO_ACCESS_KEY", "key")
	t.Setenv("MINIO_SECRET_KEY", "secret")
	cfg, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if cfg.Port != 9000 || cfg.BucketPublic != "app-public" || cfg.BucketPrivate != "app-private" {
		t.Fatalf("默认配置不正确: %+v", cfg)
	}
}

func TestPublicURLAndObjectKey(t *testing.T) {
	cfg := Config{Endpoint: "minio.local", Port: 9000, BucketPublic: "pub", BucketPrivate: "priv", PublicURL: "https://cdn.example/"}
	if got := cfg.PublicURLOf("pub", "2026/12/a b.png"); got != "https://cdn.example/pub/2026/12/a%20b.png" {
		t.Fatalf("公开地址不正确: %s", got)
	}
	if got := cfg.PublicURLOf("priv", "x"); got != "" {
		t.Fatalf("私有桶不应返回直链: %s", got)
	}
	if got := ObjectKey("PDF", "id", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)); got != "2026/12/id.pdf" {
		t.Fatalf("对象键不正确: %s", got)
	}
}
