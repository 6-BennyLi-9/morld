package game

type EventResult uint32

const (
	Ok = EventResult(iota)
	// 要求关闭当前 Event
	Close
)

type Runner[T any] func(t T) EventResult
type Sensor func(g *Game) bool

type Event interface {
	Activate(g *Game) EventResult
}

// MonoEvent 把传感器与运行器绑定为一个事件
// 传感器命中时以保存的参数执行运行器, 否则保持 Ok
type MonoEvent[T any] struct {
	sensor Sensor
	runner Runner[T]
	arg    T
}

// NewEvent 构造一个由传感器和运行器组成的事件
func NewEvent[T any](sensor Sensor, runner Runner[T], arg T) Event {
	return &MonoEvent[T]{sensor: sensor, runner: runner, arg: arg}
}

// Activate 在传感器命中时执行运行器, 否则返回 Ok
func (e *MonoEvent[T]) Activate(g *Game) EventResult {
	if e.sensor(g) {
		return e.runner(e.arg)
	}
	return Ok
}

// EventHub 管理一组事件, 在每帧激活并移除要求关闭的事件
type EventHub struct {
	events []Event
}

// Add 追加一个事件
func (h *EventHub) Add(e Event) {
	h.events = append(h.events, e)
}

// Remove 移除一个事件
// 不建议这么做, 我们更推荐通过某些手段让该 Event 主动返回 Close
func (h *EventHub) Remove(e Event) {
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
func (h *EventHub) Activate(g *Game) {
	kept := h.events[:0]
	for _, e := range h.events {
		if e.Activate(g) != Close {
			kept = append(kept, e)
		}
	}
	clear(h.events[len(kept):])
	h.events = kept
}

// Len 返回当前事件数量
func (h *EventHub) Len() int {
	return len(h.events)
}
