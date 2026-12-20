package scripts

import (
	"testing"

	"github.com/6-BennyLi-9/morld/actions"
	"github.com/6-BennyLi-9/morld/morld_tests"
	"github.com/6-BennyLi-9/morld/src/morld"
	"github.com/6-BennyLi-9/morld/src/utils"
	"github.com/hajimehoshi/ebiten/v2"
)

// 验证 Layout 始终返回固定的逻辑分辨率
func TestGameLayout(t *testing.T) {
	g := &morld.Game{}
	for _, size := range [][2]int{{0, 0}, {800, 600}, {1920, 1080}} {
		w, h := g.Layout(size[0], size[1])
		morld_tests.AssertEq(t, w, morld.ScreenWidth, "Layout(%d, %d) width", size[0], size[1])
		morld_tests.AssertEq(t, h, morld.ScreenHeight, "Layout(%d, %d) height", size[0], size[1])
	}
}

// 验证 Update 激活 main Hub 并丢弃已结束的动作
func TestGameUpdateActivatesHub(t *testing.T) {
	hub := &actions.Hub{}
	called := 0
	hub.Load(actions.NewInstance(func() { called++ }))
	g := &morld.Game{
		Events: actions.HubLibrary{"main": hub},
	}

	if err := g.Update(); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	morld_tests.AssertEq(t, called, 1, "runner call count after first Update")
	if err := g.Update(); err != nil {
		t.Fatalf("second Update() error = %v", err)
	}
	morld_tests.AssertEq(t, called, 1, "runner call count after second Update should be dropped")
}

// 验证通过别名注册的 Displayer 会挂载到 Game 并在渲染时执行
func TestGameDisplayersViaAlias(t *testing.T) {
	g := &morld.Game{
		Renderers: &utils.Displayers{},
	}

	called := 0
	display := g.Renderers
	display.Load(func(screen *ebiten.Image) actions.ActionResult {
		called++
		return actions.ResponseOk
	})

	g.Renderers.Activate(nil)
	morld_tests.AssertEq(t, called, 1, "displayer call count")

	g.Renderers.Activate(nil)
	morld_tests.AssertEq(t, called, 2, "persistent displayer call count after second Activate")
}
