package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/6-BennyLi-9/morld/assets"
	"github.com/6-BennyLi-9/morld/external/title"
	"github.com/6-BennyLi-9/morld/internal/audio"
	"github.com/6-BennyLi-9/morld/internal/card"
	"github.com/6-BennyLi-9/morld/internal/fonts"
	"github.com/6-BennyLi-9/morld/internal/i18n"
	"github.com/6-BennyLi-9/morld/internal/utils"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	ScreenWidth  = 960
	ScreenHeight = 540

	defaultLanguage = "zh-CN"
	textLeft        = 32
	textTop         = 32
	lineHeight      = 30

	cardWidth  = 172
	cardHeight = 190
	cardGap    = 10
	cardTop    = 122
)

// Game 实现了 ebiten.Game 接口
type Game struct {
	Log       *utils.Log
	Sounds    *audio.Sounds
	Locale    *i18n.Bundle
	bodyFace  text.Face
	titleFace text.Face
	AppTitle  string
	Hub       *EventHub
	Cards     *CardDemo
}

// New 创建游戏并加载所有资源, 重要事件写入 logger
func New(log *utils.Log) *Game {
	archivePath := assets.DefaultPath()
	archive, err := assets.Open(archivePath)
	if err != nil {
		log.Fatal("open asset archive %q: %v", archivePath, err)
	}
	defer func() {
		utils.AssertOk(archive.Close())
	}()
	log.Info("asset archive: %s", archivePath)

	locale, err := i18n.LoadFS(archive, "locale", defaultLanguage)
	if err != nil {
		log.Fatal("load locale: %v", err)
	}

	cards, err := NewCardDemo(archive, locale)
	if err != nil {
		log.Fatal("load card demo: %v", err)
	}

	sounds := make(audio.Sounds)
	if err := sounds.LoadFS(archive, "audio/ohno.ogg", "ohno"); err != nil {
		log.Fatal("load audio: %v", err)
	}
	if err := sounds.LoadWAVFS(archive, "audio/draw.wav", "draw"); err != nil {
		log.Fatal("load draw sound: %v", err)
	}
	if err := sounds.LoadWAVFS(archive, "audio/play.wav", "play"); err != nil {
		log.Fatal("load play sound: %v", err)
	}

	appTitle, err := title.RandTitle(*locale)
	if err != nil {
		log.Fatal("generating title: %v", err)
	}

	g := &Game{
		Log:       log,
		Sounds:    &sounds,
		Locale:    locale,
		bodyFace:  fonts.Load(17),
		titleFace: fonts.Load(28),
		AppTitle:  appTitle,
		Hub:       &EventHub{},
		Cards:     cards,
	}
	g.Log.Info("game ready: title=%q, language=%s, cards=%d/%d", appTitle, locale.Language(), cards.Registry.Len(), cards.Deck.Len())
	return g
}

// Update 推进一个逻辑帧
// 输入交互由外部事件系统驱动, 这里只负责逐帧激活事件
func (g *Game) Update() error {
	g.Hub.Activate(g)
	return nil
}

// Draw 渲染一帧, 展示卡牌演示与本地化测试内容
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 0x11, G: 0x14, B: 0x1b, A: 0xff})

	normal := color.RGBA{R: 0xd8, G: 0xe0, B: 0xea, A: 0xff}
	muted := color.RGBA{R: 0x8b, G: 0x98, B: 0xaa, A: 0xff}
	accent := color.RGBA{R: 0x7d, G: 0xd3, B: 0xc0, A: 0xff}

	t := g.Locale.T
	g.drawText(screen, g.AppTitle, textLeft, textTop, g.titleFace, accent)
	g.drawText(screen, t("screen.card_title"), textLeft, textTop+lineHeight, g.bodyFace, normal)

	piles := g.Cards.Piles
	counts := t("screen.card_piles", piles.DrawPile.Len(), piles.HandPile.Len(), piles.DiscardPile.Len(), piles.ExhaustPile.Len(), g.Cards.Deck.Len())
	g.drawText(screen, counts, textLeft, textTop+lineHeight*2, g.bodyFace, muted)

	for i, c := range piles.HandPile.Cards() {
		g.drawCard(screen, c, i, t, normal, muted, accent)
	}

	cardBottom := float64(cardTop + cardHeight)
	g.drawText(screen, t("screen.card_action", g.Cards.Action), textLeft, cardBottom+12, g.bodyFace, accent)
	g.drawText(screen, t("screen.card_hint"), textLeft, cardBottom+40, g.bodyFace, normal)
	g.drawText(screen, t("screen.play_hint"), textLeft, cardBottom+68, g.bodyFace, muted)
	g.drawText(screen, t("screen.language_hint"), textLeft, cardBottom+96, g.bodyFace, accent)

	// 本地化测试区块: 同一组 key 在切换语言后会显示不同文案
	g.drawText(screen, t("screen.test_title")+": "+t("screen.test_message"), textLeft, cardBottom+124, g.bodyFace, normal)
	g.drawText(screen, t("screen.test_args", t("language.name"), len(g.Locale.Languages())), textLeft, cardBottom+152, g.bodyFace, muted)
	g.drawText(screen, t("screen.fps", ebiten.TPS(), ebiten.ActualFPS()), textLeft, ScreenHeight-28, g.bodyFace, muted)
}

// drawCard 绘制一张手牌, 卡面信息来自卡牌定义与本地化文案
func (g *Game) drawCard(screen *ebiten.Image, c *card.Card, index int, t func(string, ...any) string, normal, muted, accent color.RGBA) {
	x := float64(textLeft + index*(cardWidth+cardGap))
	y := float64(cardTop)
	fillRect(screen, x, y, cardWidth, cardHeight, color.RGBA{R: 0x4a, G: 0x55, B: 0x66, A: 0xff})

	bg := color.RGBA{R: 0x21, G: 0x2b, B: 0x38, A: 0xff}
	switch c.Kind() {
	case card.Attack:
		bg = color.RGBA{R: 0x3b, G: 0x22, B: 0x29, A: 0xff}
	case card.Skill:
		bg = color.RGBA{R: 0x1e, G: 0x32, B: 0x3b, A: 0xff}
	}
	fillRect(screen, x+2, y+2, cardWidth-4, cardHeight-4, bg)
	fillRect(screen, x+10, y+10, 28, 28, accent)

	g.drawText(screen, fmt.Sprintf("%d", c.Cost()), x+19, y+12, g.bodyFace, color.RGBA{R: 0x11, G: 0x14, B: 0x1b, A: 0xff})
	g.drawText(screen, c.Name(g.Locale), x+44, y+13, g.bodyFace, normal)
	g.drawText(screen, t("card.kind."+c.Kind().String()), x+12, y+50, g.bodyFace, muted)
	g.drawWrapped(screen, c.Description(g.Locale), x+12, y+80, cardWidth-24, g.bodyFace, normal)
	g.drawText(screen, fmt.Sprintf("#%d", c.UID()), x+12, y+float64(cardHeight-28), g.bodyFace, muted)
}

// drawWrapped 按字体实际宽度换行绘制文本
func (g *Game) drawWrapped(screen *ebiten.Image, str string, x, y, maxWidth float64, face text.Face, col color.RGBA) {
	line := ""
	for _, r := range str {
		candidate := line + string(r)
		if line != "" && text.Advance(candidate, face) > maxWidth {
			g.drawText(screen, line, x, y, face, col)
			y += lineHeight
			line = string(r)
			continue
		}
		line = candidate
	}
	if line != "" {
		g.drawText(screen, line, x, y, face, col)
	}
}

// fillRect 用 SubImage 填充矩形区域, 避免引入额外的绘图工具包
func fillRect(screen *ebiten.Image, x, y float64, w, h int, col color.RGBA) {
	r := image.Rect(int(x), int(y), int(x)+w, int(y)+h)
	screen.SubImage(r).(*ebiten.Image).Fill(col)
}

// drawText 使用已加载的字体绘制文本, 字体由 fonts.Load 保证有效
func (g *Game) drawText(screen *ebiten.Image, str string, x, y float64, face text.Face, col color.RGBA) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(col)
	text.Draw(screen, str, face, op)
}

// Layout 返回固定的逻辑分辨率
func (g *Game) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}
