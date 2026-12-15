package morld

type EventResult bool

const (
	ResponseOk = EventResult(true)
	// 要求关闭当前 Event
	ResponseClose = EventResult(false)
)

type Runner[T any] func(t T) EventResult
type Sensor func(g *Game) bool

// 描述可以调用 Activate 生成 EventResult 的接口
// 没有按照约定以 -er 结尾, 因为我没有想到什么好词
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
	return ResponseOk
}
