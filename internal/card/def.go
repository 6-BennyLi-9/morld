package card

import (
	"math"

	"github.com/6-BennyLi-9/morld/internal/content"
	"github.com/6-BennyLi-9/morld/internal/game"
)

// 卡牌的特性, 如保留等
// 性能开销较大
type Feature struct {
	Content    content.ContentDef
	OnActivate game.Event
}
type Features []*Feature

// 卡牌类型, 如技能
type Type content.ContentDef

// 稀有度的权值, 用于计算分配抓牌可能性
// 应在 (0.0, 1.0) 内
type Rarity float64

// 使用稀有度等级计算权值
func RarityFromGrade(grade uint8) Rarity {
	return Rarity(math.Pow(2, -float64(grade)))
}

// 卡牌的原始定义
type CardDef struct {
	CardFeatures     Features
	Content          content.ContentDef
	CardType         Type
	CardRarity       Rarity
	IsAbleToResponse game.Sensor
	Response         game.Runner[*game.Game]
}

func (card *CardDef) Activate(g *game.Game) game.EventResult {
	if card.IsAbleToResponse(g) {
		return card.Response(g)
	} else {
		return game.Ok
	}
}
