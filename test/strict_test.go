package test

import (
	"testing"

	"github.com/6-BennyLi-9/morld/internal/audio"
	"github.com/6-BennyLi-9/morld/internal/card"
	"github.com/6-BennyLi-9/morld/internal/fonts"
	"github.com/6-BennyLi-9/morld/internal/i18n"
	"github.com/6-BennyLi-9/morld/internal/rng"
)

// mustPanic 校验给定调用会因空状态立即失败
func mustPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", name)
		}
	}()
	fn()
}

// 验证 nil Card 的方法不再静默返回零值
func TestStrictNilCardPanics(t *testing.T) {
	var c *card.Card
	mustPanic(t, "Clone", func() { c.Clone() })
	mustPanic(t, "UID", func() { c.UID() })
	mustPanic(t, "Def", func() { c.Def() })
	mustPanic(t, "Cost", func() { c.Cost() })
	mustPanic(t, "ModifyCost", func() { c.ModifyCost(1) })
	mustPanic(t, "ResetCost", func() { c.ResetCost() })
	mustPanic(t, "NameKey", func() { c.NameKey() })
	mustPanic(t, "DescriptionKey", func() { c.DescriptionKey() })
	mustPanic(t, "Name", func() { c.Name(nil) })
	mustPanic(t, "Description", func() { c.Description(nil) })
	mustPanic(t, "Kind", func() { c.Kind() })
	mustPanic(t, "Target", func() { c.Target() })
	mustPanic(t, "Effects", func() { c.Effects() })
	mustPanic(t, "HasKeyword", func() { c.HasKeyword(card.KeywordExhaust) })
}

// 验证有效 Card 遇到空语言包时快速失败
func TestStrictNilLocalePanics(t *testing.T) {
	c := card.NewCard(&card.Sources{ID: "x", Name: "card.x.name", Kind: card.Attack})
	mustPanic(t, "Name with nil locale", func() { c.Name(nil) })
	mustPanic(t, "Description with nil locale", func() { c.Description(nil) })
}

// 验证 nil Pile 与 nil Deck 的方法快速失败
func TestStrictNilPileAndDeckPanics(t *testing.T) {
	var p *card.Pile
	mustPanic(t, "Pile.Zone", func() { p.Zone() })
	mustPanic(t, "Pile.Len", func() { p.Len() })
	mustPanic(t, "Pile.Cards", func() { p.Cards() })
	mustPanic(t, "Pile.Clear", func() { p.Clear() })
	mustPanic(t, "Pile.Add", func() { p.Add(nil) })
	mustPanic(t, "Pile.AddBottom", func() { p.AddBottom(nil) })
	mustPanic(t, "Pile.Peek", func() { p.Peek() })
	mustPanic(t, "Pile.Pop", func() { p.Pop() })
	mustPanic(t, "Pile.Take", func() { p.Take(1) })
	mustPanic(t, "Pile.Contains", func() { p.Contains(1) })
	mustPanic(t, "Pile.Shuffle", func() { p.Shuffle(nil) })
	mustPanic(t, "Pile.MoveAllTo", func() { p.MoveAllTo(card.NewPile(card.DrawZone)) })

	var d *card.Deck
	mustPanic(t, "Deck.Add", func() { d.Add(nil) })
	mustPanic(t, "Deck.Remove", func() { d.Remove(1) })
	mustPanic(t, "Deck.Cards", func() { d.Cards() })
	mustPanic(t, "Deck.Len", func() { d.Len() })
	mustPanic(t, "Deck.Contains", func() { d.Contains(1) })
	mustPanic(t, "Deck.Clone", func() { d.Clone() })
}

// 验证 nil Piles 与 nil Registry 的方法快速失败
func TestStrictNilPilesAndRegistryPanics(t *testing.T) {
	var piles *card.Piles
	mustPanic(t, "Piles.Pile", func() { piles.Pile(card.DrawZone) })
	mustPanic(t, "Piles.Total", func() { piles.Total() })
	mustPanic(t, "Piles.DrawOne", func() { piles.DrawOne() })
	mustPanic(t, "Piles.Draw", func() { piles.Draw(1) })
	mustPanic(t, "Piles.Discard", func() { piles.Discard(1) })
	mustPanic(t, "Piles.Play", func() { piles.Play(1) })
	mustPanic(t, "Piles.Exhaust", func() { piles.Exhaust(1) })
	mustPanic(t, "Piles.DiscardHand", func() { piles.DiscardHand() })
	mustPanic(t, "Piles.Reshuffle", func() { piles.Reshuffle() })
	mustPanic(t, "Piles.Move", func() { piles.Move(1, card.DrawZone) })
	mustPanic(t, "Piles.AddToDraw", func() { piles.AddToDraw(nil) })
	mustPanic(t, "Piles.AddToHand", func() { piles.AddToHand(nil) })
	mustPanic(t, "NewPiles with nil deck", func() { card.NewPiles(nil, nil) })

	var reg *card.Registry
	mustPanic(t, "Registry.Register", func() { reg.Register(nil) })
	mustPanic(t, "Registry.Def", func() { reg.Def("x") })
	mustPanic(t, "Registry.Cards", func() { reg.Cards() })
	mustPanic(t, "Registry.Len", func() { reg.Len() })
	mustPanic(t, "Registry.LoadFS", func() { reg.LoadFS(nil, "cards") })
}

// 验证注册表拒绝缺少名称或类型的不完整定义
func TestStrictRegistryRejectsIncompleteDefinition(t *testing.T) {
	if _, err := card.NewRegistry(&card.Sources{ID: "x", Kind: card.Attack}); err == nil {
		t.Fatal("NewRegistry accepted a definition without name")
	}
	if _, err := card.NewRegistry(&card.Sources{ID: "x", Name: "card.x.name"}); err == nil {
		t.Fatal("NewRegistry accepted a definition without kind")
	}
	if _, err := card.NewRegistry(&card.Sources{Name: "card.x.name", Kind: card.Attack}); err == nil {
		t.Fatal("NewRegistry accepted a definition without id")
	}
}

// 验证未加载的音效与空片段立即失败
func TestStrictSoundsPlayMissing(t *testing.T) {
	sounds := make(audio.Sounds)
	mustPanic(t, "Sounds.Play missing", func() { sounds.Play("missing") })
	sounds["empty"] = nil
	mustPanic(t, "Sounds.Play nil", func() { sounds.Play("empty") })

	var s *audio.Sound
	mustPanic(t, "Sound.Play nil", func() { s.Play() })
}

// 验证字体加载永不返回 nil
func TestStrictFontsNeverNil(t *testing.T) {
	if fonts.Load(17) == nil {
		t.Fatal("fonts.Load returned nil")
	}
}

// 验证合法的空状态仍然可用, 不被严格化误伤
func TestStrictLegitimateEmptyStates(t *testing.T) {
	p := card.NewPile(card.DrawZone)
	if c, ok := p.Peek(); ok || c != nil {
		t.Fatalf("empty Pile.Peek = %v, %t", c, ok)
	}
	if c, ok := p.Pop(); ok || c != nil {
		t.Fatalf("empty Pile.Pop = %v, %t", c, ok)
	}

	deck := card.NewDeck()
	piles := card.NewPiles(deck, rng.NewRandomInt32WithSeed(1))
	if drawn := piles.Draw(3); len(drawn) != 0 {
		t.Fatalf("Draw from empty piles = %d cards", len(drawn))
	}
	if _, ok := piles.Pile(card.DeckZone); ok {
		t.Fatal("Pile(DeckZone) returned a combat pile")
	}

	reg, err := card.NewRegistry()
	if err != nil {
		t.Fatalf("NewRegistry() error = %v", err)
	}
	if def, ok := reg.Def("missing"); ok || def != nil {
		t.Fatalf("Def(missing) = %v, %t", def, ok)
	}
	if reg.Cards() == nil {
		t.Fatal("Cards() returned nil for an empty registry")
	}

	if got := card.NewFeature(); got != nil {
		t.Fatalf("NewFeature() = %v, want nil", got)
	}

	bundle, err := i18n.LoadFS(nil, "locale", "zh-CN")
	if err == nil || bundle != nil {
		t.Fatalf("LoadFS(nil) = %v, %v; want error", bundle, err)
	}
}
