package morld

// Hub 管理一组事件, 在每帧激活并移除要求关闭的事件
type Hub struct {
	events []Event
}

// Add 追加一个事件
func (h *Hub) Add(e Event) {
	h.events = append(h.events, e)
}

// Remove 移除一个事件
// 不建议这么做, 我们更推荐通过某些手段让该 Event 主动返回 Close
func (h *Hub) Remove(e Event) {
	kept := h.events[:0]
	for _, cur := range h.events {
		if cur != e {
			kept = append(kept, cur)
		}
	}
	clear(h.events[len(kept):])
	h.events = kept
}

// Activate 激活所有事件, 丢弃返回 Close 的事件
func (h *Hub) Activate(g *Game) {
	kept := h.events[:0]
	for _, e := range h.events {
		if e.Activate(g) != ResponseClose {
			kept = append(kept, e)
		}
	}
	clear(h.events[len(kept):])
	h.events = kept
}

// Len 返回当前事件数量
func (h *Hub) Len() int {
	return len(h.events)
}

type HubLibrary map[string]*Hub
