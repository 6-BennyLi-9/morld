package main

import (
	"log"

	"github.com/6-BennyLi-9/morld/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	ebiten.SetWindowSize(game.ScreenWidth, game.ScreenHeight)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	g, err := game.New()
	if err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowTitle(g.AppTitle)
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
