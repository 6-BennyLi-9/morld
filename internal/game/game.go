package game

import (
	"fmt"
	"image/color"

	"github.com/6-BennyLi-9/morld/external/title"
	"github.com/6-BennyLi-9/morld/internal/audio"
	"github.com/6-BennyLi-9/morld/internal/fonts"
	"github.com/6-BennyLi-9/morld/internal/i18n"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	ScreenWidth  = 960
	ScreenHeight = 540

	defaultLanguage = "zh-CN"
	textLeft        = 32
	textTop         = 32
	lineHeight      = 30
)

// Game 实现了 ebiten.Game 接口。
type Game struct {
	MSounds   *audio.Sounds
	locale    *i18n.Bundle
	bodyFace  text.Face
	titleFace text.Face
	AppTitle  string
}

// New 创建游戏并加载所有资源。
func New() (*Game, error) {
	sounds := make(audio.Sounds)
	err := sounds.Load("assets/audio/ohno.ogg", "ohno")
	if err != nil {
		return nil, fmt.Errorf("load assets: %w", err)
	}

	locale, err := i18n.Load("assets/locale", defaultLanguage)
	if err != nil {
		return nil, fmt.Errorf("load locale: %w", err)
	}

	appTitle, err := title.RandTitle(*locale)
	if err != nil {
		return nil, fmt.Errorf("generating title: %w", err)
	}

	return &Game{
		MSounds:   &sounds,
		locale:    locale,
		bodyFace:  fonts.Load(17),
		titleFace: fonts.Load(28),
		AppTitle:  appTitle,
	}, nil
}

// Locale 返回当前使用的语言包，便于外部检查本地化状态。
func (g *Game) Locale() *i18n.Bundle {
	return g.locale
}

// Update 推进一个逻辑帧。
func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyL) {
		g.locale.NextLanguage()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.MSounds.Play("ohno")
	}
	return nil
}

// Draw 渲染一帧，并在初始屏幕显示本地化测试内容。
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 0x11, G: 0x14, B: 0x1b, A: 0xff})

	normal := color.RGBA{R: 0xd8, G: 0xe0, B: 0xea, A: 0xff}
	muted := color.RGBA{R: 0x8b, G: 0x98, B: 0xaa, A: 0xff}
	accent := color.RGBA{R: 0x7d, G: 0xd3, B: 0xc0, A: 0xff}

	t := g.locale.T
	g.drawText(screen, g.AppTitle, textLeft, textTop, g.titleFace, accent)

	// 本地化测试区块：同一组 key 在切换语言后会显示不同文案。
	g.drawText(screen, t("screen.test_title"), textLeft, textTop+lineHeight*4, g.titleFace, normal)
	g.drawText(screen, t("screen.test_message"), textLeft, textTop+lineHeight*6, g.bodyFace, normal)
	g.drawText(screen, t("screen.test_args", t("language.name"), len(g.locale.Languages())), textLeft, textTop+lineHeight*7, g.bodyFace, muted)

	g.drawText(screen, t("screen.play_hint"), textLeft, textTop+lineHeight*9, g.bodyFace, normal)
	g.drawText(screen, t("screen.language_hint"), textLeft, textTop+lineHeight*10, g.bodyFace, accent)

	g.drawText(screen, t("screen.fps", ebiten.TPS(), ebiten.ActualFPS()), textLeft, ScreenHeight-28, g.bodyFace, muted)
}

// drawText 使用已加载的字体绘制文本；字体不可用时退回到内置调试字体。
func (g *Game) drawText(screen *ebiten.Image, str string, x, y float64, face text.Face, col color.RGBA) {
	if face == nil {
		ebitenutil.DebugPrintAt(screen, str, int(x), int(y))
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(col)
	text.Draw(screen, str, face, op)
}

// Layout 返回固定的逻辑分辨率。
func (g *Game) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}
