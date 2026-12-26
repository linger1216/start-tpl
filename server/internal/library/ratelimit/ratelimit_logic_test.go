package ratelimit

import (
	"context"
	"testing"
)

// 登录限流键应按 IP 生成，空 IP 返回空键表示跳过限流。
func TestLoginKeyBuildsKeyFromIP(t *testing.T) {
	if got := LoginKey(""); got != "" {
		t.Fatalf("空 IP 应返回空键: %q", got)
	}
	if got := LoginKey("203.0.113.7"); got != "login:ip:203.0.113.7" {
		t.Fatalf("IPv4 限流键不正确: %q", got)
	}
	if got := LoginKey("::1"); got != "login:ip:::1" {
		t.Fatalf("IPv6 限流键不正确: %q", got)
	}
}

// 空限流键应恒为允许，不访问数据库。
func TestIsWithinLimitAllowsEmptyKey(t *testing.T) {
	allowed, err := IsWithinLimit(context.Background(), "", 0)
	if err != nil || !allowed {
		t.Fatalf("空键应恒允许: allowed=%v err=%v", allowed, err)
	}
}

// 空限流键计数时应为空操作，不访问数据库。
func TestIncrementIgnoresEmptyKey(t *testing.T) {
	if err := Increment(context.Background(), ""); err != nil {
		t.Fatalf("空键自增不应报错: %v", err)
	}
}
