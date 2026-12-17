package test

import (
	"testing"

	"github.com/6-BennyLi-9/morld/actions"
	"github.com/6-BennyLi-9/morld/src/morld"
	"github.com/6-BennyLi-9/morld/src/utils"
	"github.com/hajimehoshi/ebiten/v2"
)

// 验证 Layout 始终返回固定的逻辑分辨率
func TestGameLayout(t *testing.T) {
	g := &morld.Game{}
	for _, size := range [][2]int{{0, 0}, {800, 600}, {1920, 1080}} {
		w, h := g.Layout(size[0], size[1])
		if w != morld.ScreenWidth || h != morld.ScreenHeight {
			t.Errorf("Layout(%d, %d) = (%d, %d), want (%d, %d)",
				size[0], size[1], w, h, morld.ScreenWidth, morld.ScreenHeight)
		}
	}
}

// 验证 Update 激活 main Hub 并丢弃已结束的动作
func TestGameUpdateActivatesHub(t *testing.T) {
	hub := &actions.Hub{}
	called := 0
	hub.Load(actions.NewInstance(func() { called++ }))
	g := &morld.Game{
		MainHubLibrary: actions.HubLibrary{"main": hub},
	}

	if err := g.Update(); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if called != 1 {
		t.Fatalf("runner called %d times after first Update, want 1", called)
	}
	if err := g.Update(); err != nil {
		t.Fatalf("second Update() error = %v", err)
	}
	if called != 1 {
		t.Errorf("runner called %d times after second Update, want 1 (should be dropped)", called)
	}
}

// 验证通过别名注册的 Displayer 会挂载到 Game 并在渲染时执行
func TestGameDisplayersViaAlias(t *testing.T) {
	g := &morld.Game{
		MainDisplayers: &utils.Displayers{},
	}

	called := 0
	display := g.MainDisplayers
	display.Load(func(screen *ebiten.Image) actions.ActionResult {
		called++
		return actions.ResponseOk
	})

	g.MainDisplayers.Activate(nil)
	if called != 1 {
		t.Fatalf("displayer called %d times, want 1", called)
	}

	g.MainDisplayers.Activate(nil)
	if called != 2 {
		t.Errorf("persistent displayer called %d times after second Activate, want 2", called)
	}
}
