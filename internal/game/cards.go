package game

import (
	"fmt"
	"io/fs"

	"github.com/6-BennyLi-9/morld/internal/card"
	"github.com/6-BennyLi-9/morld/internal/i18n"
)

// 每种卡牌定义放入牌组的张数与初始手牌上限
const (
	demoCopiesPerDef = 3
	demoHandSize     = 5
)

// CardDemo 保存卡牌演示使用的注册表, 牌组, 战斗牌堆与最近操作文案
type CardDemo struct {
	Registry *card.Registry
	Deck     *card.Deck
	Piles    *card.Piles
	Action   string
}

// NewCardDemo 从资源包加载卡牌定义, 构造持久牌组并抽取初始手牌
func NewCardDemo(archive fs.FS, locale *i18n.Bundle) (*CardDemo, error) {
	if archive == nil {
		return nil, fmt.Errorf("card demo: nil file system")
	}
	if locale == nil {
		return nil, fmt.Errorf("card demo: nil locale")
	}
	registry, err := card.NewRegistry()
	if err != nil {
		return nil, err
	}
	if err := registry.LoadFS(archive, "cards"); err != nil {
		return nil, err
	}
	if registry.Len() == 0 {
		return nil, fmt.Errorf("card demo: no card definitions loaded")
	}

	deck := card.NewDeck()
	for _, def := range registry.Cards() {
		for i := 0; i < demoCopiesPerDef; i++ {
			deck.Add(card.NewCard(def))
		}
	}
	piles := card.NewPiles(deck, nil)
	piles.Draw(demoHandSize)

	d := &CardDemo{
		Registry: registry,
		Deck:     deck,
		Piles:    piles,
		Action:   locale.T("card.action.start"),
	}
	return d, nil
}

// Draw 从抽牌堆抽取一张牌, 抽牌堆空时由牌堆自动重洗弃牌堆, 返回是否抽到牌
func (d *CardDemo) Draw(locale *i18n.Bundle) bool {
	if len(d.Piles.Draw(1)) > 0 {
		d.Action = locale.T("card.action.draw", 1)
		return true
	}
	d.Action = locale.T("card.action.no_cards")
	return false
}

// Play 打出手中第 index 张牌, 索引从零开始, 返回是否成功出牌
func (d *CardDemo) Play(index int, locale *i18n.Bundle) bool {
	hand := d.Piles.HandPile.Cards()
	if index < 0 || index >= len(hand) {
		d.Action = locale.T("card.action.invalid")
		return false
	}
	c := hand[index]
	zone, ok := d.Piles.Play(c.UID())
	if !ok {
		d.Action = locale.T("card.action.invalid")
		return false
	}
	d.Action = locale.T("card.action.play", c.Name(locale), locale.T("card.zone."+zone.String()))
	return true
}

// EndTurn 弃掉未保留的手牌并重新抽满手牌, 返回本次抽到的张数
func (d *CardDemo) EndTurn(locale *i18n.Bundle) int {
	discarded := d.Piles.DiscardHand()
	drawn := len(d.Piles.Draw(demoHandSize))
	d.Action = locale.T("card.action.end_turn", discarded, drawn)
	return drawn
}

// Reshuffle 手动把弃牌堆洗回抽牌堆, 返回洗回的张数
func (d *CardDemo) Reshuffle(locale *i18n.Bundle) int {
	n := d.Piles.Reshuffle()
	if n == 0 {
		d.Action = locale.T("card.action.no_reshuffle")
		return 0
	}
	d.Action = locale.T("card.action.reshuffle", n)
	return n
}
