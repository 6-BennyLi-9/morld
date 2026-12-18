package actions

// 为真时表示事件结束, 因此或运算会表示: 若满足任意条件则停止事件
type ActionResult bool

const (
	ResponseOk = ActionResult(true)
	// 要求关闭当前 Action
	ResponseClose = ActionResult(false)
)

func ResponseCloseIf(logic bool) ActionResult {
	return ActionResult(logic)
}
func (res ActionResult) OtherwiseCloseIf(logic bool) ActionResult {
	return ActionResult(bool(res) || logic)
}

type Sensor func() bool

func (one Sensor) Or(another Sensor) Sensor {
	return func() bool {
		return one() || another()
	}
}

func (one Sensor) And(another Sensor) Sensor {
	return func() bool {
		return one() && another()
	}
}

func (one Sensor) Not() Sensor {
	return func() bool {
		return !one()
	}
}

func (one Sensor) Xor(another Sensor) Sensor {
	return func() bool {
		return one() != another()
	}
}

// Xnor 返回两个传感器结果相同时为真, 不同时为假的新传感器
func (one Sensor) Xnor(another Sensor) Sensor {
	return func() bool {
		return one() == another()
	}
}

func (one Sensor) Nand(another Sensor) Sensor {
	return func() bool {
		return !(one() && another())
	}
}

func (one Sensor) Nor(another Sensor) Sensor {
	return func() bool {
		return !(one() || another())
	}
}

// Implies 返回原传感器为假或另一个传感器为真时为真, 仅原传感器为真且另一个为假时为假的新传感器
func (one Sensor) Implies(another Sensor) Sensor {
	return func() bool {
		return !one() || another()
	}
}

type Runner func() ActionResult

func NewInstance(fn func()) Runner {
	return func() ActionResult {
		fn()
		return ResponseClose
	}
}
func NewEndless(fn func()) Runner {
	return func() ActionResult {
		fn()
		return ResponseOk
	}
}

func NewSequence(fn ...Runner) Runner {
	return func() ActionResult {
		if len(fn) == 0 {
			return ResponseClose
		} else {
			if fn[0]() == ResponseClose {
				fn = fn[1:]
			}
			return ResponseOk
		}
	}
}

// 将传感器和执行器绑定在一起, 当且仅当传感器触发时运行
func NewConnected(s Sensor, r Runner) Runner {
	return func() ActionResult {
		if s() {
			return r()
		}
		return ResponseOk
	}
}

// 使用 [NewConnected] 和 [NewInstance] 绑定实现
func NewConnectedInstance(s Sensor, r func()) Runner {
	return NewConnected(s, NewInstance(r))
}

// 用于管理多重的并发 Runner
type Hub struct {
	subs []Runner
}

// Activate 激活所有 Runner, 丢弃返回 ResponseClose 的 Runner
func (h *Hub) Activate() {
	kept := h.subs[:0]
	for _, piece := range h.subs {
		if piece() == ResponseOk {
			kept = append(kept, piece)
		}
	}
	clear(h.subs[len(kept):])
	h.subs = kept
}

func (h *Hub) Load(sub Runner) {
	h.subs = append(h.subs, sub)
}

type HubLibrary map[string]*Hub

func (h *HubLibrary) Init(sub string) {
	(*h)[sub] = &Hub{}
}
