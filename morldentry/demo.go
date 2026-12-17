package morldentry

import (
	"image/color"

	"github.com/6-BennyLi-9/morld/actions"
	"github.com/6-BennyLi-9/morld/src/morld"
	"github.com/6-BennyLi-9/morld/src/utils"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	textLeft   = 32
	textTop    = 32
	lineHeight = 30
)

// AddDemoEvents 组装测试 demo 使用的输入事件
func AddDemoEvents(g *morld.Game) {
	main := g.MainHubLibrary["main"]

	// 按 L 切换语言
	main.Load(actions.NewConnected(
		morld.NewKeySensor(ebiten.KeyL),
		func() actions.ActionResult {
			lang := g.Locale.NextLanguage()
			g.Log.Info("language switched to %s", lang)
			return actions.ResponseOk
		},
	))

	// 按空格或鼠标左键播放音效
	main.Load(actions.NewConnected(
		morld.NewKeySensor(ebiten.KeySpace).Or(morld.NewMouseSensor(ebiten.MouseButtonLeft)),
		func() actions.ActionResult {
			g.Sounds.Play("ohno")
			return actions.ResponseOk
		},
	))

	normal := color.RGBA{R: 0xd8, G: 0xe0, B: 0xea, A: 0xff}
	muted := color.RGBA{R: 0x8b, G: 0x98, B: 0xaa, A: 0xff}
	accent := color.RGBA{R: 0x7d, G: 0xd3, B: 0xc0, A: 0xff}

	face_title := g.Faces["title"]
	face_body := g.Faces["body"]

	t := g.Locale.T
	display := g.MainDisplayers
	display.Load(utils.DebugDisply(func(screen *ebiten.Image) {
		g.DrawText(screen, g.AppTitle, textLeft, textTop, face_title, accent)
	}))
	// 本地化测试区块: 同一组 key 在切换语言后会显示不同文案
	display.Load(utils.DebugDisply(func(screen *ebiten.Image) {
		g.DrawText(screen, t("screen.test_title"), textLeft, textTop+lineHeight*4, face_title, normal)
		g.DrawText(screen, t("screen.test_message"), textLeft, textTop+lineHeight*6, face_body, normal)
		g.DrawText(screen, t("screen.test_args", t("language.name"), len(g.Locale.Languages())), textLeft, textTop+lineHeight*7, face_body, muted)

		g.DrawText(screen, t("screen.play_hint"), textLeft, textTop+lineHeight*9, face_body, normal)
		g.DrawText(screen, t("screen.language_hint"), textLeft, textTop+lineHeight*10, face_body, accent)

		g.DrawText(screen, t("screen.fps", ebiten.TPS(), ebiten.ActualFPS()), textLeft, morld.ScreenHeight-28, face_body, muted)
	}))
}
