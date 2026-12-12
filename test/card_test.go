package test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/6-BennyLi-9/morld/assets"
	"github.com/6-BennyLi-9/morld/internal/card"
	"github.com/6-BennyLi-9/morld/internal/i18n"
	"github.com/6-BennyLi-9/morld/internal/rng"
)

func newTestCard(id card.ID, kind card.Type, keywords ...card.Keyword) *card.Card {
	return card.NewCard(&card.Sources{
		ID:       id,
		Name:     i18n.BundleKey("card." + id + ".name"),
		Kind:     kind,
		Cost:     1,
		Target:   card.TargetEnemy,
		Keywords: keywords,
		Effects:  []card.Effect{{Kind: card.EffectDamage, Value: 6}},
	})
}

// 验证卡面数据来自静态定义, 运行时费用修正可独立增减
func TestCardCostAndStaticData(t *testing.T) {
	def := &card.Sources{
		ID:       "strike",
		Cost:     1,
		Keywords: []card.Keyword{card.KeywordExhaust},
		Effects:  []card.Effect{{Kind: card.EffectDamage, Value: 6, Times: 2}},
	}
	c := card.NewCard(def)
	if c.Cost() != 1 {
		t.Fatalf("new card Cost() = %d, want 1", c.Cost())
	}
	effects := c.Effects()
	if len(effects) != 1 || effects[0].Value != 6 || effects[0].Count() != 2 {
		t.Fatalf("Effects() = %+v, want damage 6 twice", effects)
	}
	if !c.HasKeyword(card.KeywordExhaust) || c.HasKeyword(card.KeywordRetain) {
		t.Fatal("card keywords do not match the definition")
	}
	c.ModifyCost(3)
	if c.Cost() != 4 {
		t.Fatalf("Cost() after ModifyCost = %d, want 4", c.Cost())
	}
	c.ModifyCost(-10)
	if c.Cost() != 0 {
		t.Fatalf("Cost() with negative result = %d, want 0", c.Cost())
	}
	c.ResetCost()
	if c.Cost() != 1 {
		t.Fatalf("Cost() after ResetCost = %d, want 1", c.Cost())
	}
}

// 验证注册表从 fs.FS 读取 JSON 定义并拒绝重复 ID
func TestRegistryLoadFS(t *testing.T) {
	fsys := fstest.MapFS{
		"cards/strike.json": &fstest.MapFile{Data: []byte(`{"id":"strike","name":"card.strike.name","kind":"attack","cost":1,"target":"enemy","effects":[{"kind":"damage","value":6}],"features":[{"name":"card.feature.attack","description":"card.feature.attack.desc"}]}`)},
		"cards/defend.json": &fstest.MapFile{Data: []byte(`{"id":"defend","name":"card.defend.name","kind":"skill","cost":1,"effects":[{"kind":"block","value":5}]}`)},
		"cards/notes.txt":   &fstest.MapFile{Data: []byte("ignored")},
	}
	reg, err := card.NewRegistry()
	if err != nil {
		t.Fatalf("NewRegistry() error = %v", err)
	}
	if err := reg.LoadFS(fsys, "cards"); err != nil {
		t.Fatalf("LoadFS() error = %v", err)
	}
	if reg.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", reg.Len())
	}
	def, ok := reg.Def("strike")
	if !ok || def.Kind != card.Attack || def.Target != card.TargetEnemy {
		t.Fatalf("Def(strike) = %+v, %t", def, ok)
	}
	if len(def.Effects) != 1 || def.Effects[0].Value != 6 {
		t.Fatalf("Def(strike).Effects = %+v", def.Effects)
	}
	if def.Features.Len() != 1 || def.Features.Items()[0].Name != "card.feature.attack" {
		t.Fatalf("Def(strike).Features = %+v", def.Features.Items())
	}
	c := card.NewCard(def)
	if c.Cost() != 1 || c.Effects()[0].Value != 6 {
		t.Fatalf("card from JSON = cost %d, effects %+v", c.Cost(), c.Effects())
	}
	if _, err := card.NewRegistry(def, def); err == nil {
		t.Fatal("NewRegistry() with duplicate id succeeded")
	}
	if cards := reg.Cards(); len(cards) != 2 || cards[0].ID != "defend" {
		t.Fatalf("Cards() = %+v, want sorted by id", cards)
	}
}

// 验证 Feature 作为字段类型的构造, 空值和 JSON 往返
func TestFeatureField(t *testing.T) {
	feature := card.MonoFeature{Name: "card.feature.test", Description: "card.feature.test.desc"}
	def := &card.Sources{ID: "test", Kind: card.Attack, Rarity: card.RarityBasic, Features: card.NewFeature(feature)}
	if def.Features.Len() != 1 || def.Features.Items()[0].Name != feature.Name {
		t.Fatalf("Features = %+v", def.Features.Items())
	}
	empty := &card.Sources{ID: "empty"}
	if empty.Features != nil || empty.Features.Len() != 0 || empty.Features.Items() != nil {
		t.Fatal("empty Features should be nil")
	}
	if got := card.NewFeature(); got != nil {
		t.Fatalf("NewFeature() = %v, want nil", got)
	}
	data, err := json.Marshal(def)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	var decoded card.Sources
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if decoded.Features.Len() != 1 || decoded.Features.Items()[0].Description != feature.Description {
		t.Fatalf("decoded Features = %+v", decoded.Features.Items())
	}
}

// 验证卡面文案复用 i18n.Bundle 渲染
func TestCardLocalizedText(t *testing.T) {
	fsys := fstest.MapFS{
		"locale/zh-CN.json": &fstest.MapFile{Data: []byte(`{"card.strike.name":"打击","card.strike.desc":"造成 6 点伤害"}`)},
	}
	bundle, err := i18n.LoadFS(fsys, "locale", "zh-CN")
	if err != nil {
		t.Fatalf("LoadFS() error = %v", err)
	}
	c := card.NewCard(&card.Sources{
		ID:          "strike",
		Name:        "card.strike.name",
		Description: "card.strike.desc",
	})
	if got := c.Name(bundle); got != "打击" {
		t.Fatalf("Name() = %q, want 打击", got)
	}
	if got := c.Description(bundle); got != "造成 6 点伤害" {
		t.Fatalf("Description() = %q, want 造成 6 点伤害", got)
	}
}

// 验证牌组克隆会生成新实例且不影响原牌组
func TestDeckCloneCreatesNewInstances(t *testing.T) {
	a := newTestCard("a", card.Attack)
	b := newTestCard("b", card.Skill)
	deck := card.NewDeck(a, b)
	if deck.Len() != 2 || !deck.Contains(a.UID()) || !deck.Contains(b.UID()) {
		t.Fatalf("deck = %d cards, missing original instances", deck.Len())
	}
	clone := deck.Clone()
	if clone.Len() != 2 || clone.Contains(a.UID()) || clone.Contains(b.UID()) {
		t.Fatal("clone reused original instance uid")
	}
	first := clone.Cards()[0]
	removed, ok := clone.Remove(first.UID())
	if !ok || removed.UID() != first.UID() || clone.Len() != 1 {
		t.Fatalf("Remove() = %v, %t; len = %d", removed, ok, clone.Len())
	}
	if deck.Len() != 2 {
		t.Fatalf("original deck len = %d, want 2", deck.Len())
	}
}

// 验证牌堆的堆顶堆底操作与按 UID 取出
func TestPileTopBottomAndTake(t *testing.T) {
	a := newTestCard("a", card.Attack)
	b := newTestCard("b", card.Skill)
	c := newTestCard("c", card.Skill)
	p := card.NewPile(card.DrawZone)
	p.Add(a)
	p.Add(b)
	p.AddBottom(c)
	if p.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", p.Len())
	}
	if top, ok := p.Peek(); !ok || top.UID() != b.UID() {
		t.Fatalf("Peek() = %v, %t, want card b", top, ok)
	}
	if popped, ok := p.Pop(); !ok || popped.UID() != b.UID() {
		t.Fatalf("Pop() = %v, %t, want card b", popped, ok)
	}
	if taken, ok := p.Take(a.UID()); !ok || taken.UID() != a.UID() {
		t.Fatalf("Take(a) = %v, %t", taken, ok)
	}
	if p.Len() != 1 || !p.Contains(c.UID()) {
		t.Fatalf("remaining pile = %d cards, missing card c", p.Len())
	}
	p.Clear()
	if p.Len() != 0 {
		t.Fatalf("Len() after Clear = %d, want 0", p.Len())
	}
}

// 验证抽牌堆空时自动重洗弃牌堆, 两堆都空时停止抽牌
func TestDrawReshufflesDiscardWhenDrawEmpty(t *testing.T) {
	deck := card.NewDeck(
		newTestCard("a", card.Attack),
		newTestCard("b", card.Skill),
		newTestCard("c", card.Skill),
	)
	piles := card.NewPiles(deck, rng.NewRandomInt32WithSeed(9))
	if piles.Total() != 3 || piles.DrawPile.Len() != 3 || piles.HandPile.Len() != 0 {
		t.Fatalf("initial piles: total %d, draw %d, hand %d", piles.Total(), piles.DrawPile.Len(), piles.HandPile.Len())
	}
	if drawn := piles.Draw(2); len(drawn) != 2 || piles.DrawPile.Len() != 1 {
		t.Fatalf("first Draw() = %d cards, draw pile %d", len(drawn), piles.DrawPile.Len())
	}
	if n := piles.DiscardHand(); n != 2 || piles.DiscardPile.Len() != 2 {
		t.Fatalf("DiscardHand() = %d, discard pile %d", n, piles.DiscardPile.Len())
	}
	if drawn := piles.Draw(2); len(drawn) != 2 || piles.DiscardPile.Len() != 0 || piles.DrawPile.Len() != 1 {
		t.Fatalf("second Draw() = %d cards, draw %d, discard %d", len(drawn), piles.DrawPile.Len(), piles.DiscardPile.Len())
	}
	if drawn := piles.Draw(3); len(drawn) != 1 || piles.HandPile.Len() != 3 {
		t.Fatalf("Draw() with empty piles = %d cards, hand %d", len(drawn), piles.HandPile.Len())
	}
	if piles.Total() != 3 {
		t.Fatalf("Total() = %d, want 3", piles.Total())
	}
}

// 验证卡牌定义与文案可以从外部资源包端到端加载
func TestLoadCardsFromArchive(t *testing.T) {
	packPath := filepath.Join(t.TempDir(), assets.DefaultName)
	if err := assets.Pack(filepath.Join("..", "assets"), packPath); err != nil {
		t.Fatalf("pack assets: %v", err)
	}
	archive, err := assets.Open(packPath)
	if err != nil {
		t.Fatalf("open asset archive: %v", err)
	}
	defer archive.Close()

	reg, err := card.NewRegistry()
	if err != nil {
		t.Fatalf("NewRegistry() error = %v", err)
	}
	if err := reg.LoadFS(archive, "cards"); err != nil {
		t.Fatalf("LoadFS() error = %v", err)
	}
	if reg.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", reg.Len())
	}
	def, ok := reg.Def("strike")
	if !ok || def.Kind != card.Attack || len(def.Effects) != 1 {
		t.Fatalf("Def(strike) = %+v, %t", def, ok)
	}
	bundle, err := i18n.LoadFS(archive, "locale", "zh-CN")
	if err != nil {
		t.Fatalf("load locale: %v", err)
	}
	c := card.NewCard(def)
	if got := c.Name(bundle); got != "打击" {
		t.Fatalf("Name() = %q, want 打击", got)
	}
}

// 验证相同种子的洗牌结果可复现
func TestShuffleDeterministicWithSeed(t *testing.T) {
	newPile := func() *card.Pile {
		p := card.NewPile(card.DrawZone)
		for i := 0; i < 8; i++ {
			p.Add(newTestCard(card.ID(fmt.Sprintf("c%d", i)), card.Skill))
		}
		return p
	}
	first, second := newPile(), newPile()
	first.Shuffle(rng.NewRandomInt32WithSeed(42))
	second.Shuffle(rng.NewRandomInt32WithSeed(42))
	left, right := first.Cards(), second.Cards()
	for i := range left {
		if left[i].Def().ID != right[i].Def().ID {
			t.Fatalf("shuffle #%d = %s, want %s", i, left[i].Def().ID, right[i].Def().ID)
		}
	}
}

// 验证出牌分流, Retain 保留以及跨区域消耗
func TestPlayDiscardExhaustAndRetain(t *testing.T) {
	normal := newTestCard("normal", card.Attack)
	exhaust := newTestCard("exhaust", card.Attack, card.KeywordExhaust)
	retain := newTestCard("retain", card.Skill, card.KeywordRetain)
	piles := card.NewPiles(card.NewDeck(normal, exhaust, retain), rng.NewRandomInt32WithSeed(7))
	drawn := piles.Draw(3)
	var exhaustCard, normalCard, retainCard *card.Card
	for _, c := range drawn {
		switch {
		case c.HasKeyword(card.KeywordExhaust):
			exhaustCard = c
		case c.HasKeyword(card.KeywordRetain):
			retainCard = c
		default:
			normalCard = c
		}
	}
	if exhaustCard == nil || normalCard == nil || retainCard == nil {
		t.Fatal("drawn cards are missing the expected instances")
	}
	if zone, ok := piles.Play(exhaustCard.UID()); !ok || zone != card.ExhaustZone {
		t.Fatalf("Play(exhaust) = %s, %t", zone, ok)
	}
	if zone, ok := piles.Play(normalCard.UID()); !ok || zone != card.DiscardZone {
		t.Fatalf("Play(normal) = %s, %t", zone, ok)
	}
	if _, ok := piles.Play(normalCard.UID()); ok {
		t.Fatal("Play() on a played card succeeded")
	}
	if n := piles.DiscardHand(); n != 0 || piles.HandPile.Len() != 1 || !piles.HandPile.Contains(retainCard.UID()) {
		t.Fatalf("DiscardHand() = %d, hand = %d", n, piles.HandPile.Len())
	}
	if piles.ExhaustPile.Len() != 1 || piles.DiscardPile.Len() != 1 {
		t.Fatalf("exhaust %d, discard %d", piles.ExhaustPile.Len(), piles.DiscardPile.Len())
	}
	if !piles.Exhaust(normalCard.UID()) || piles.DiscardPile.Len() != 0 {
		t.Fatal("Exhaust() failed for a card in the discard pile")
	}
	if piles.Total() != 3 {
		t.Fatalf("Total() = %d, want 3", piles.Total())
	}
}

// 验证消耗可以从任意战斗牌堆取牌, 移动不支持持久牌组区域
func TestExhaustFromAnyPileAndMove(t *testing.T) {
	cards := []*card.Card{
		newTestCard("a", card.Attack),
		newTestCard("b", card.Skill),
		newTestCard("c", card.Skill),
		newTestCard("d", card.Skill),
	}
	piles := card.NewPiles(card.NewDeck(cards...), rng.NewRandomInt32WithSeed(3))
	piles.Draw(2)
	drawCards := piles.DrawPile.Cards()
	handCards := piles.HandPile.Cards()
	if len(drawCards) != 2 || len(handCards) != 2 {
		t.Fatalf("draw %d, hand %d", len(drawCards), len(handCards))
	}
	if !piles.Exhaust(drawCards[0].UID()) || !piles.Exhaust(handCards[0].UID()) {
		t.Fatal("Exhaust() failed for a card in draw or hand")
	}
	if piles.ExhaustPile.Len() != 2 || piles.DrawPile.Len() != 1 || piles.HandPile.Len() != 1 {
		t.Fatalf("exhaust %d, draw %d, hand %d", piles.ExhaustPile.Len(), piles.DrawPile.Len(), piles.HandPile.Len())
	}
	remaining, ok := piles.HandPile.Peek()
	if !ok {
		t.Fatal("no card left in hand")
	}
	if !piles.Move(remaining.UID(), card.DrawZone) || piles.DrawPile.Len() != 2 {
		t.Fatal("Move() did not put the card into the draw pile")
	}
	if piles.Move(remaining.UID(), card.DeckZone) {
		t.Fatal("Move() accepted the persistent deck zone")
	}
	if _, ok := piles.Pile(card.DeckZone); ok {
		t.Fatal("Pile(DeckZone) returned a combat pile")
	}
	if piles.Total() != 4 {
		t.Fatalf("Total() = %d, want 4", piles.Total())
	}
}
