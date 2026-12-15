package morldentry

import (
	"github.com/6-BennyLi-9/morld/actions"
	"github.com/6-BennyLi-9/morld/src/morld"
	"github.com/hajimehoshi/ebiten/v2"
)

// AddDemoEvents 组装测试 demo 使用的输入事件
func AddDemoEvents(g *morld.Game) {
	hub := g.MainHubLibrary["main"]

	// 按 L 切换语言
	hub.Load(actions.NewConnected(
		morld.NewKeySensor(ebiten.KeyL),
		func() actions.ActionResult {
			lang := g.Locale.NextLanguage()
			g.Log.Info("language switched to %s", lang)
			return actions.ResponseOk
		},
	))

	// 按空格或鼠标左键播放音效
	hub.Load(actions.NewConnected(
		morld.NewKeySensor(ebiten.KeySpace).Or(morld.NewMouseSensor(ebiten.MouseButtonLeft)),
		func() actions.ActionResult {
			g.Sounds.Play("ohno")
			return actions.ResponseOk
		},
	))
}
