// Package sse 提供进程内 SSE 订阅/广播。
package sse

import "sync"

// Hub 是频道 → 订阅者集合的内存事件总线。
type Hub struct {
	mu       sync.RWMutex
	channels map[string]map[chan struct{}]struct{}
}

// NewHub 创建总线。
func NewHub() *Hub {
	return &Hub{channels: make(map[string]map[chan struct{}]struct{})}
}

// Subscribe 订阅频道;返回通知通道和取消函数。
func (h *Hub) Subscribe(channel string) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	subs := h.channels[channel]
	if subs == nil {
		subs = make(map[chan struct{}]struct{})
		h.channels[channel] = subs
	}
	subs[ch] = struct{}{}
	h.mu.Unlock()
	cancel := func() {
		h.mu.Lock()
		if subs := h.channels[channel]; subs != nil {
			delete(subs, ch)
			if len(subs) == 0 {
				delete(h.channels, channel)
			}
		}
		h.mu.Unlock()
	}
	return ch, cancel
}

// Publish 非阻塞通知频道订阅者。
func (h *Hub) Publish(channel string) {
	h.mu.RLock()
	subs := h.channels[channel]
	targets := make([]chan struct{}, 0, len(subs))
	for ch := range subs {
		targets = append(targets, ch)
	}
	h.mu.RUnlock()
	for _, ch := range targets {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// Default 是进程内默认总线。
var Default = NewHub()
