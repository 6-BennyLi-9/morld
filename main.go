package main

import (
	"github.com/6-BennyLi-9/morld/external/content"
	"github.com/6-BennyLi-9/morld/internal/game"
	"github.com/6-BennyLi-9/morld/internal/utils"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	log := utils.New("logs")
	defer func() {
		utils.AssertOk(log.Close())
	}()

	g := game.New(log)
	content.AddDemoEvents(g)

	ebiten.SetWindowSize(game.ScreenWidth, game.ScreenHeight)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle(g.AppTitle)

	log.Info("game started")
	log.AssertOk(ebiten.RunGame(g))
	log.Info("game exited")
}
