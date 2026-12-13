package content

import (
	"github.com/6-BennyLi-9/morld/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// AddDemoEvents 组装测试 demo 使用的输入事件
func AddDemoEvents(g *game.Game) {
	// 按 L 切换语言, 卡牌文案随语言包一起切换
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

	// 按 1 到 5 打出对应位置的手牌
	slots := [...]ebiten.Key{ebiten.KeyDigit1, ebiten.KeyDigit2, ebiten.KeyDigit3, ebiten.KeyDigit4, ebiten.KeyDigit5}
	for i, key := range slots {
		index := i
		addKeyEvent(g, key, func(cur *game.Game) {
			if cur.Cards.Play(index, cur.Locale) {
				cur.Sounds.Play("play")
			}
			cur.Log.Info("card demo: play hand slot %d", index+1)
		})
	}

	// 按 D 抽一张牌, 按 E 结束回合, 按 R 手动重洗弃牌堆
	addKeyEvent(g, ebiten.KeyD, func(cur *game.Game) {
		if cur.Cards.Draw(cur.Locale) {
			cur.Sounds.Play("draw")
		}
		cur.Log.Info("card demo: draw one card")
	})
	addKeyEvent(g, ebiten.KeyE, func(cur *game.Game) {
		if drawn := cur.Cards.EndTurn(cur.Locale); drawn > 0 {
			cur.Sounds.Play("draw")
		}
		cur.Log.Info("card demo: end turn")
	})
	addKeyEvent(g, ebiten.KeyR, func(cur *game.Game) {
		if moved := cur.Cards.Reshuffle(cur.Locale); moved > 0 {
			cur.Sounds.Play("draw")
		}
		cur.Log.Info("card demo: reshuffle discard pile")
	})
}

// addKeyEvent 把一个按键及其处理函数注册到事件中心
func addKeyEvent(g *game.Game, key ebiten.Key, run func(*game.Game)) {
	g.Hub.Add(game.NewEvent(
		func(*game.Game) bool {
			return inpututil.IsKeyJustPressed(key)
		},
		func(cur *game.Game) game.EventResult {
			run(cur)
			return game.Ok
		},
		g,
	))
}
