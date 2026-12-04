package sse

import (
	"testing"
	"time"
)

func TestHubPublish(t *testing.T) {
	hub := NewHub()
	ch, cancel := hub.Subscribe("notice:u1")
	defer cancel()
	hub.Publish("notice:u1")
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("订阅者未收到通知")
	}
	hub.Publish("notice:u2")
	select {
	case <-ch:
		t.Fatal("不应收到其它频道通知")
	case <-time.After(20 * time.Millisecond):
	}
}

func TestHubCancel(t *testing.T) {
	hub := NewHub()
	_, cancel := hub.Subscribe("notice:u1")
	cancel()
	hub.Publish("notice:u1")
	hub.mu.RLock()
	_, exists := hub.channels["notice:u1"]
	hub.mu.RUnlock()
	if exists {
		t.Fatal("取消后频道应清理")
	}
}
