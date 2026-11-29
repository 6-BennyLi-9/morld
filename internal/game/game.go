package game

import (
	"fmt"
	"image/color"

	"github.com/6-BennyLi-9/morld/internal/audio"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	// ScreenWidth 和 ScreenHeight 定义逻辑分辨率。
	ScreenWidth  = 960
	ScreenHeight = 540
)

// Game 实现了 ebiten.Game 接口。
type Game struct {
	MSounds *audio.Sounds
}

// New 创建游戏并加载所有资源。
func New() (*Game, error) {
	sounds := make(audio.Sounds)
	err := sounds.Load("assets/audio/ohno.ogg", "ohno")
	if err != nil {
		return nil, fmt.Errorf("load assets: %w", err)
	}
	return &Game{MSounds: &sounds}, nil
}

// Update 推进一个逻辑帧。
func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		g.MSounds.Play("ohno")
	}
	return nil
}

// Draw 渲染一帧。
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 0x11, G: 0x14, B: 0x1b, A: 0xff})

	ebitenutil.DebugPrintAt(screen, "MORLD", 32, 32)
	ebitenutil.DebugPrintAt(screen, "Go + Ebitengine desktop game skeleton", 32, 56)
	ebitenutil.DebugPrintAt(screen, "Press SPACE or click to play ohno.ogg", 32, 80)
	ebitenutil.DebugPrintAt(
		screen,
		fmt.Sprintf("TPS: %d / FPS: %.0f", ebiten.TPS(), ebiten.ActualFPS()),
		32, ScreenHeight-28,
	)
}

// Layout 返回固定的逻辑分辨率。
func (g *Game) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}
