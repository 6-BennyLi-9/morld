package test

import (
	"testing"
	"testing/fstest"

	"github.com/6-BennyLi-9/morld/internal/game"
	"github.com/6-BennyLi-9/morld/internal/i18n"
)

// cardDemoFS 返回卡牌演示测试用的最小资源包
func cardDemoFS() fstest.MapFS {
	return fstest.MapFS{
		"cards/strike.json": &fstest.MapFile{Data: []byte(`{"id":"strike","name":"card.strike.name","kind":"attack","cost":1,"target":"enemy","effects":[{"kind":"damage","value":6}]}`)},
		"cards/defend.json": &fstest.MapFile{Data: []byte(`{"id":"defend","name":"card.defend.name","kind":"skill","cost":1,"target":"self","effects":[{"kind":"block","value":5}]}`)},
		"locale/zh-CN.json": &fstest.MapFile{Data: []byte(`{
			"card.action.draw": "drew %d",
			"card.action.end_turn": "end %d %d",
			"card.action.invalid": "invalid slot",
			"card.action.no_reshuffle": "empty discard",
			"card.action.play": "played %s into %s",
			"card.action.reshuffle": "reshuffled %d",
			"card.action.start": "demo started"
		}`)},
	}
}

// 验证演示牌堆初始化, 出牌, 抽牌, 结束回合与重洗的完整流程
func TestCardDemoFlow(t *testing.T) {
	fsys := cardDemoFS()
	bundle, err := i18n.LoadFS(fsys, "locale", "zh-CN")
	if err != nil {
		t.Fatalf("LoadFS() error = %v", err)
	}
	demo, err := game.NewCardDemo(fsys, bundle)
	if err != nil {
		t.Fatalf("NewCardDemo() error = %v", err)
	}
	if demo.Registry.Len() != 2 || demo.Deck.Len() != 6 {
		t.Fatalf("registry %d defs, deck %d cards, want 2 and 6", demo.Registry.Len(), demo.Deck.Len())
	}
	if demo.Piles.HandPile.Len() != 5 || demo.Piles.DrawPile.Len() != 1 {
		t.Fatalf("initial hand %d, draw %d, want 5 and 1", demo.Piles.HandPile.Len(), demo.Piles.DrawPile.Len())
	}

	first := demo.Piles.HandPile.Cards()[0]
	if !demo.Play(0, bundle) {
		t.Fatal("Play() returned false for a valid hand card")
	}
	if demo.Piles.HandPile.Len() != 4 || !demo.Piles.DiscardPile.Contains(first.UID()) {
		t.Fatal("Play() did not move the first hand card to the discard pile")
	}
	wantAction := bundle.T("card.action.play", first.Name(bundle), bundle.T("card.zone.discard"))
	if demo.Action != wantAction {
		t.Fatalf("action after Play() = %q, want %q", demo.Action, wantAction)
	}

	if demo.Play(99, bundle) {
		t.Fatal("Play() returned true for an invalid hand slot")
	}
	if demo.Action != bundle.T("card.action.invalid") {
		t.Fatalf("action after invalid Play() = %q", demo.Action)
	}

	if !demo.Draw(bundle) {
		t.Fatal("Draw() returned false with cards available")
	}
	if demo.Piles.HandPile.Len() != 5 || demo.Piles.DrawPile.Len() != 0 {
		t.Fatalf("after Draw(): hand %d, draw %d, want 5 and 0", demo.Piles.HandPile.Len(), demo.Piles.DrawPile.Len())
	}

	if drawn := demo.EndTurn(bundle); drawn != 5 {
		t.Fatalf("EndTurn() drew %d cards, want 5", drawn)
	}
	if demo.Piles.HandPile.Len() != 5 || demo.Piles.DiscardPile.Len() != 0 || demo.Piles.Total() != 6 {
		t.Fatalf("after EndTurn(): hand %d, discard %d, total %d", demo.Piles.HandPile.Len(), demo.Piles.DiscardPile.Len(), demo.Piles.Total())
	}

	if moved := demo.Reshuffle(bundle); moved != 0 {
		t.Fatalf("Reshuffle() moved %d cards, want 0", moved)
	}
	if demo.Action != bundle.T("card.action.no_reshuffle") {
		t.Fatalf("action after empty Reshuffle() = %q", demo.Action)
	}
}
