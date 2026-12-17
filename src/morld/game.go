package morld

import (
	"image/color"

	"github.com/6-BennyLi-9/morld/actions"
	"github.com/6-BennyLi-9/morld/assets"
	"github.com/6-BennyLi-9/morld/src/contentutil/fonts"
	"github.com/6-BennyLi-9/morld/src/contentutil/i18n"
	"github.com/6-BennyLi-9/morld/src/contentutil/morldaudio"
	"github.com/6-BennyLi-9/morld/src/utils"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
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

// Game 实现了 ebiten.Game 接口
type Game struct {
	Log            *utils.Log
	Sounds         *morldaudio.Sounds
	Locale         *i18n.Bundle
	Faces          fonts.Faces
	AppTitle       string
	MainHubLibrary actions.HubLibrary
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

	sounds := make(morldaudio.Sounds)
	if err := sounds.LoadFS(archive, "audio/ohno.ogg", "ohno"); err != nil {
		log.Fatal("load audio: %v", err)
	}

	locale, err := i18n.LoadFS(archive, "locale", defaultLanguage)
	if err != nil {
		log.Fatal("load locale: %v", err)
	}

	appTitle, err := RandTitle(*locale)
	if err != nil {
		log.Fatal("generating title: %v", err)
	}

	hub_library := make(actions.HubLibrary)
	hub_library.Init("main")
	hub_library.Init("display")

	faces := make(fonts.Faces)
	faces["body"] = fonts.Load(17)
	faces["title"] = fonts.Load(28)

	g := &Game{
		Log:            log,
		Sounds:         &sounds,
		Locale:         locale,
		Faces:          faces,
		AppTitle:       appTitle,
		MainHubLibrary: hub_library,
	}
	g.Log.Info("game ready: title=%q, language=%s", appTitle, locale.Language())
	return g
}

// Update 推进一个逻辑帧
// 输入交互由外部事件系统驱动, 这里只保留渲染所需的空实现
func (g *Game) Update() error {
	g.MainHubLibrary["main"].Activate()
	return nil
}

// Draw 渲染一帧, 并在初始屏幕显示本地化测试内容
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 0x11, G: 0x14, B: 0x1b, A: 0xff})

	normal := color.RGBA{R: 0xd8, G: 0xe0, B: 0xea, A: 0xff}
	muted := color.RGBA{R: 0x8b, G: 0x98, B: 0xaa, A: 0xff}
	accent := color.RGBA{R: 0x7d, G: 0xd3, B: 0xc0, A: 0xff}

	face_title := g.Faces["title"]
	face_body := g.Faces["body"]

	t := g.Locale.T
	g.DrawText(screen, g.AppTitle, textLeft, textTop, face_title, accent)

	// 本地化测试区块: 同一组 key 在切换语言后会显示不同文案
	g.DrawText(screen, t("screen.test_title"), textLeft, textTop+lineHeight*4, face_title, normal)
	g.DrawText(screen, t("screen.test_message"), textLeft, textTop+lineHeight*6, face_body, normal)
	g.DrawText(screen, t("screen.test_args", t("language.name"), len(g.Locale.Languages())), textLeft, textTop+lineHeight*7, face_body, muted)

	g.DrawText(screen, t("screen.play_hint"), textLeft, textTop+lineHeight*9, face_body, normal)
	g.DrawText(screen, t("screen.language_hint"), textLeft, textTop+lineHeight*10, face_body, accent)

	g.DrawText(screen, t("screen.fps", ebiten.TPS(), ebiten.ActualFPS()), textLeft, ScreenHeight-28, face_body, muted)
}

// DrawText 使用已加载的字体绘制文本; 字体不可用时退回到内置调试字体
func (g *Game) DrawText(screen *ebiten.Image, str string, x, y float64, face text.Face, col color.RGBA) {
	if face == nil {
		ebitenutil.DebugPrintAt(screen, str, int(x), int(y))
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(col)
	text.Draw(screen, str, face, op)
}

// Layout 返回固定的逻辑分辨率
func (g *Game) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}
