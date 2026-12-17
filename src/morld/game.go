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
)

// Game 实现了 ebiten.Game 接口
type Game struct {
	Log            *utils.Log
	Sounds         *morldaudio.Sounds
	Locale         *i18n.Bundle
	Faces          fonts.Faces
	AppTitle       string
	MainHubLibrary actions.HubLibrary
	MainDisplayers *utils.Displayers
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
		MainDisplayers: &utils.Displayers{},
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
	g.MainDisplayers.Activate(screen)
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
