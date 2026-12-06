package main

import (
	"github.com/6-BennyLi-9/morld/internal/game"
	"github.com/6-BennyLi-9/morld/internal/utils"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	ebiten.SetWindowSize(game.ScreenWidth, game.ScreenHeight)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	g := utils.Parse(game.New())

	ebiten.SetWindowTitle(g.AppTitle)
	utils.AssertOk(ebiten.RunGame(g))
}
