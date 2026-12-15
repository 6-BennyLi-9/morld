package actions

type ActionResult bool

const (
	ResponseOk = ActionResult(true)
	// 要求关闭当前 Action
	ResponseClose = ActionResult(false)
)

type Runner func() ActionResult
type Sensor func() bool

// 用于管理多重的并发 Runner
type Hub struct {
	subs []Runner
}

func (h *Hub) Activate() {
	kept := make([]Runner, 1)

	for _, piece := range h.subs {
		if piece() == ResponseOk {
			kept = append(kept, piece)
		}
	}

	h.subs = kept
}

func (h *Hub) Load(sub Runner) {
	h.subs = append(h.subs, sub)
}

type HubLibrary map[string]*Hub
