package event

import "github.com/6-BennyLi-9/morld/internal/game"

type EventResult uint32

const (
	Ok = EventResult(iota)
	// 要求关闭当前 Event
	Close
)

type Runner[T any] func(t T) EventResult
type Sensor func(g *game.Game) bool

type Event interface {
	Activate(g *game.Game) EventResult
}
