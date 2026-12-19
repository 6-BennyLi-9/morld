package morld

import (
	"github.com/6-BennyLi-9/morld/actions"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func NewKeySensor(key ebiten.Key) actions.Sensor {
	return func() bool {
		return inpututil.IsKeyJustPressed(key)
	}
}
func NewMouseSensor(key ebiten.MouseButton) actions.Sensor {
	return func() bool {
		return inpututil.IsMouseButtonJustPressed(key)
	}
}
