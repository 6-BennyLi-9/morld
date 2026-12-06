package main

import (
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

	ebiten.SetWindowSize(game.ScreenWidth, game.ScreenHeight)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle(g.AppTitle)

	if err := ebiten.RunGame(g); err != nil {
		utils.AssertOk(log.Err("run game: %v", err))
	}
	utils.AssertOk(log.Info("game exited"))
}
