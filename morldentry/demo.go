package morldentry

import (
	game "github.com/6-BennyLi-9/morld/src/morld"
	"github.com/hajimehoshi/ebiten/v2"
)

// AddDemoEvents 组装测试 demo 使用的输入事件
func AddDemoEvents(g *game.Game) {
	hub := g.MainHubLibrary["main"]

	// 按 L 切换语言
	hub.Add(game.NewEvent(
		game.NewKeySensor(ebiten.KeyL),
		func(cur *game.Game) game.EventResult {
			lang := cur.Locale.NextLanguage()
			cur.Log.Info("language switched to %s", lang)
			return game.ResponseOk
		},
		g,
	))

	// 按空格或鼠标左键播放音效
	hub.Add(game.NewEvent(
		game.NewKeySensor(ebiten.KeySpace).Or(game.NewMouseSensor(ebiten.MouseButtonLeft)),
		func(cur *game.Game) game.EventResult {
			cur.Sounds.Play("ohno")
			return game.ResponseOk
		},
		g,
	))
}
