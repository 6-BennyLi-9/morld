package main

import (
	"github.com/6-BennyLi-9/morld/morldentry"
	"github.com/6-BennyLi-9/morld/src/morld"
	"github.com/6-BennyLi-9/morld/src/utils"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	log := utils.New("logs")
	defer func() {
		utils.AssertOk(log.Close())
	}()

	g := morld.New(log)
	morldentry.AddDemoEvents(g)

	ebiten.SetWindowSize(morld.ScreenWidth, morld.ScreenHeight)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle(g.AppTitle)

	log.Info("game started")
	defer log.Info("game exited")
	log.AssertOk(ebiten.RunGame(g))
}
