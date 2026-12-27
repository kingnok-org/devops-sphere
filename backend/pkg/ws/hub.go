// Package ws 提供按 runID 分组的发布订阅中心，用于构建日志实时推送。
package ws

import (
	"sync"
	"time"
)

// Message WebSocket 推送消息
type Message struct {
	Type      string `json:"type"` // log / stage / status / ping
	RunID     uint   `json:"runId,omitempty"`
	Stage     string `json:"stage,omitempty"`
	Task      string `json:"task,omitempty"`
	Stream    string `json:"stream,omitempty"` // stdout / stderr / system
	Content   string `json:"content,omitempty"`
	Status    string `json:"status,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

// NewMessage 快速构造消息
func NewMessage(typ string, runID uint) Message {
	return Message{Type: typ, RunID: runID, Timestamp: time.Now().UnixMilli()}
}

// Hub 日志推送中心
type Hub struct {
	mu    sync.RWMutex
	rooms map[uint]map[chan []byte]struct{}
}

// NewHub 创建推送中心
func NewHub() *Hub {
	return &Hub{rooms: make(map[uint]map[chan []byte]struct{})}
}

// Subscribe 订阅指定 run 的消息
func (h *Hub) Subscribe(runID uint) (<-chan []byte, func()) {
	ch := make(chan []byte, 256)
	h.mu.Lock()
	if _, ok := h.rooms[runID]; !ok {
		h.rooms[runID] = make(map[chan []byte]struct{})
	}
	h.rooms[runID][ch] = struct{}{}
	h.mu.Unlock()

	unsubscribe := func() {
		h.mu.Lock()
		if subs, ok := h.rooms[runID]; ok {
			if _, exists := subs[ch]; exists {
				delete(subs, ch)
				close(ch)
			}
			if len(subs) == 0 {
				delete(h.rooms, runID)
			}
		}
		h.mu.Unlock()
	}
	return ch, unsubscribe
}

// Publish 广播消息，订阅者消费过慢时丢弃消息，避免阻塞执行器
func (h *Hub) Publish(runID uint, payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.rooms[runID] {
		select {
		case ch <- payload:
		default:
		}
	}
}

// Subscribers 返回订阅者数量
func (h *Hub) Subscribers(runID uint) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.rooms[runID])
}
