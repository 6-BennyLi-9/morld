package test

import (
	"reflect"
	"testing"

	"github.com/6-BennyLi-9/morld/actions"
)

// 验证 NewInstance 每次执行动作后返回关闭
func TestNewInstance(t *testing.T) {
	called := 0
	runner := actions.NewInstance(func() { called++ })

	if got := runner(); got != actions.ResponseClose {
		t.Errorf("first call = %v, want ResponseClose", got)
	}
	if got := runner(); got != actions.ResponseClose {
		t.Errorf("second call = %v, want ResponseClose", got)
	}
	if called != 2 {
		t.Errorf("action called %d times, want 2", called)
	}
}

// 验证 NewEndless 每次激活都执行动作并保持打开
func TestNewEndless(t *testing.T) {
	called := 0
	runner := actions.NewEndless(func() { called++ })

	for i := 0; i < 3; i++ {
		if got := runner(); got != actions.ResponseOk {
			t.Errorf("call #%d = %v, want ResponseOk", i, got)
		}
	}
	if called != 3 {
		t.Errorf("action called %d times, want 3", called)
	}
}

// 验证 NewSequence 逐个推进一次性动作, 耗尽后关闭
func TestNewSequence(t *testing.T) {
	var order []int
	first := actions.NewInstance(func() { order = append(order, 1) })
	second := actions.NewInstance(func() { order = append(order, 2) })
	seq := actions.NewSequence(first, second)

	if got := seq(); got != actions.ResponseOk {
		t.Errorf("call #1 = %v, want ResponseOk", got)
	}
	if got := seq(); got != actions.ResponseOk {
		t.Errorf("call #2 = %v, want ResponseOk", got)
	}
	if got := seq(); got != actions.ResponseClose {
		t.Errorf("call #3 = %v, want ResponseClose", got)
	}
	if want := []int{1, 2}; !reflect.DeepEqual(order, want) {
		t.Errorf("execution order = %v, want %v", order, want)
	}
}

// 验证 NewSequence 遇到保持打开的动作时不会推进到后续动作
func TestNewSequenceStaysOnEndless(t *testing.T) {
	var order []int
	endless := actions.NewEndless(func() { order = append(order, 1) })
	later := actions.NewInstance(func() { order = append(order, 2) })
	seq := actions.NewSequence(endless, later)

	for i := 0; i < 3; i++ {
		if got := seq(); got != actions.ResponseOk {
			t.Fatalf("call #%d = %v, want ResponseOk", i, got)
		}
	}
	if len(order) != 3 {
		t.Fatalf("action called %d times, want 3", len(order))
	}
	for _, v := range order {
		if v != 1 {
			t.Errorf("later action executed, order = %v", order)
			break
		}
	}
}

// 验证空序列直接返回关闭
func TestNewSequenceEmpty(t *testing.T) {
	seq := actions.NewSequence()
	if got := seq(); got != actions.ResponseClose {
		t.Errorf("empty sequence = %v, want ResponseClose", got)
	}
}

// 验证 NewConnected 仅在传感器触发时执行动作
func TestNewConnected(t *testing.T) {
	active := true
	called := 0
	runner := actions.NewConnected(
		func() bool { return active },
		actions.NewInstance(func() { called++ }),
	)

	if got := runner(); got != actions.ResponseClose {
		t.Errorf("active sensor = %v, want ResponseClose from inner runner", got)
	}
	if called != 1 {
		t.Errorf("action called %d times, want 1", called)
	}

	active = false
	if got := runner(); got != actions.ResponseOk {
		t.Errorf("inactive sensor = %v, want ResponseOk", got)
	}
	if called != 1 {
		t.Errorf("inactive sensor executed action, called = %d", called)
	}
}

// 验证传感器的或与非组合
func TestSensorLogic(t *testing.T) {
	yes := actions.Sensor(func() bool { return true })
	no := actions.Sensor(func() bool { return false })

	cases := []struct {
		name string
		got  bool
		want bool
	}{
		{"yes or no", yes.Or(no)(), true},
		{"no or no", no.Or(no)(), false},
		{"yes or yes", yes.Or(yes)(), true},
		{"yes and no", yes.And(no)(), false},
		{"no and no", no.And(no)(), false},
		{"yes and yes", yes.And(yes)(), true},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %t, want %t", c.name, c.got, c.want)
		}
	}
}

// 验证 Hub 激活全部动作并丢弃已关闭的动作
func TestHubActivate(t *testing.T) {
	var hub actions.Hub
	var order []int
	hub.Load(actions.NewInstance(func() { order = append(order, 1) }))
	hub.Load(actions.NewInstance(func() { order = append(order, 2) }))
	hub.Load(actions.NewEndless(func() { order = append(order, 3) }))

	hub.Activate()
	if want := []int{1, 2, 3}; !reflect.DeepEqual(order, want) {
		t.Fatalf("first activation order = %v, want %v", order, want)
	}

	order = nil
	hub.Activate()
	if want := []int{3}; !reflect.DeepEqual(order, want) {
		t.Fatalf("second activation order = %v, want %v", order, want)
	}
}

// 验证空 Hub 可安全激活
func TestHubActivateEmpty(t *testing.T) {
	var hub actions.Hub
	hub.Activate()
}

// 验证传感器的取反与复合布尔逻辑
func TestSensorLogicDerived(t *testing.T) {
	yes := actions.Sensor(func() bool { return true })
	no := actions.Sensor(func() bool { return false })

	cases := []struct {
		name string
		got  bool
		want bool
	}{
		{"not yes", yes.Not()(), false},
		{"not no", no.Not()(), true},
		{"not not yes", yes.Not().Not()(), true},
		{"yes xor yes", yes.Xor(yes)(), false},
		{"yes xor no", yes.Xor(no)(), true},
		{"no xor yes", no.Xor(yes)(), true},
		{"no xor no", no.Xor(no)(), false},
		{"yes xnor yes", yes.Xnor(yes)(), true},
		{"yes xnor no", yes.Xnor(no)(), false},
		{"no xnor yes", no.Xnor(yes)(), false},
		{"no xnor no", no.Xnor(no)(), true},
		{"yes nand yes", yes.Nand(yes)(), false},
		{"yes nand no", yes.Nand(no)(), true},
		{"no nand yes", no.Nand(yes)(), true},
		{"no nand no", no.Nand(no)(), true},
		{"yes nor yes", yes.Nor(yes)(), false},
		{"yes nor no", yes.Nor(no)(), false},
		{"no nor yes", no.Nor(yes)(), false},
		{"no nor no", no.Nor(no)(), true},
		{"yes implies yes", yes.Implies(yes)(), true},
		{"yes implies no", yes.Implies(no)(), false},
		{"no implies yes", no.Implies(yes)(), true},
		{"no implies no", no.Implies(no)(), true},
		{"chain and not", yes.And(no.Not())(), true},
		{"chain or double not", no.Or(yes.Not().Not())(), true},
		{"chain nand or", yes.Nand(no.Or(no))(), true},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %t, want %t", c.name, c.got, c.want)
		}
	}
}
