package utils

import (
	"github.com/6-BennyLi-9/morld/actions"
	"github.com/hajimehoshi/ebiten/v2"
)

type Displayer func(screen *ebiten.Image) actions.ActionResult

// 永不停止
func DebugDisply(fn func(screen *ebiten.Image)) Displayer {
	return func(screen *ebiten.Image) actions.ActionResult {
		fn(screen)
		return actions.ResponseOk
	}
}

type Displayers struct {
	subs []Displayer
}

// Activate 激活所有 Displayer, 丢弃返回 ResponseClose 的 Displayer
func (d *Displayers) Activate(screen *ebiten.Image) {
	kept := d.subs[:0]
	for _, piece := range d.subs {
		if piece(screen) == actions.ResponseOk {
			kept = append(kept, piece)
		}
	}
	clear(d.subs[len(kept):])
	d.subs = kept
}

func (d *Displayers) Load(sub Displayer) {
	d.subs = append(d.subs, sub)
}
