package content

import (
	"github.com/6-BennyLi-9/morld/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// AddDemoEvents 组装测试 demo 使用的输入事件
func AddDemoEvents(g *game.Game) {
	// 按 L 切换语言
	g.Hub.Add(game.NewEvent(
		func(*game.Game) bool {
			return inpututil.IsKeyJustPressed(ebiten.KeyL)
		},
		func(cur *game.Game) game.EventResult {
			lang := cur.Locale.NextLanguage()
			cur.Log.Info("language switched to %s", lang)
			return game.Ok
		},
		g,
	))

	// 按空格或鼠标左键播放音效
	g.Hub.Add(game.NewEvent(
		func(*game.Game) bool {
			return inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
				inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
		},
		func(cur *game.Game) game.EventResult {
			cur.Sounds.Play("ohno")
			return game.Ok
		},
		g,
	))
}
