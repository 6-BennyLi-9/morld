package morld

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func NewKeySensor(key ebiten.Key) Sensor {
	return func(*Game) bool {
		return inpututil.IsKeyJustPressed(key)
	}
}
func NewMouseSensor(key ebiten.MouseButton) Sensor {
	return func(*Game) bool {
		return inpututil.IsMouseButtonJustPressed(key)
	}
}

func (one Sensor) Or(another Sensor) Sensor {
	return func(g *Game) bool {
		return one(g) || another(g)
	}
}

func (one Sensor) And(another Sensor) Sensor {
	return func(g *Game) bool {
		return one(g) && another(g)
	}
}
