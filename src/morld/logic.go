package morld

import (
	"github.com/6-BennyLi-9/morld/actions"
	"github.com/6-BennyLi-9/morld/src/contentutil/i18n"
	"github.com/6-BennyLi-9/morld/src/utils"
)

type subLogic struct {
	Factor utils.StringFactory
	Runner actions.Runner
}

type CardLogicChain struct {
	logics []subLogic
}

func (l *CardLogicChain) pushBack(val subLogic) {
	l.logics = append(l.logics, val)
}

func (l CardLogicChain) Description() string {
	result := ""

	for _, sub := range l.logics {
		result = sub.Factor(result)
	}

	return result
}

type CardLogicFactory struct {
	chain  CardLogicChain
	hub    *actions.HubLibrary
	bundle *i18n.Bundle
}

func (g *Game) NewCardLogicFactory() CardLogicFactory {
	return CardLogicFactory{
		hub:    &g.Events,
		bundle: g.Locale,
	}
}

func (f *CardLogicFactory) DealDamage(damage uint32) {
	f.chain.pushBack(subLogic{
		Factor: func(s string) string {
			s += f.bundle.K("card.logic.deal_damage", damage)
			s += f.bundle.K("lang.period")
			return s
		},
		Runner: func() actions.ActionResult {
			// TODO: undone
			panic("undone")
			// return actions.ResponseClose
		},
	})
}

func (f *CardLogicFactory) DealDamageAimless(damage uint32) {
	f.chain.pushBack(subLogic{
		Factor: func(s string) string {
			s += f.bundle.K("card.logic.deal_damage_aimless", damage)
			s += f.bundle.K("lang.period")
			return s
		},
		Runner: func() actions.ActionResult {
			panic("undone")
			// return actions.ResponseClose
		},
	})
}

func (f *CardLogicFactory) DealMultiDamage(damage, cnt uint32) {
	f.chain.pushBack(subLogic{
		Factor: func(s string) string {
			s += f.bundle.K("card.logic.deal_multi_damage", damage, cnt)
			s += f.bundle.K("lang.period")
			return s
		},
		Runner: func() actions.ActionResult {
			panic("undone")
			// return actions.ResponseClose
		},
	})
}

func (f *CardLogicFactory) DealMultiDamageAimless(damage, cnt uint32) {
	f.chain.pushBack(subLogic{
		Factor: func(s string) string {
			s += f.bundle.K("card.logic.deal_multi_damage_aimless", damage, cnt)
			s += f.bundle.K("lang.period")
			return s
		},
		Runner: func() actions.ActionResult {
			panic("undone")
			// return actions.ResponseClose
		},
	})
}

func (f *CardLogicFactory) DealAreaDamage(damage uint32) {
	f.chain.pushBack(subLogic{
		Factor: func(s string) string {
			s += f.bundle.K("card.logic.deal_area_damage", damage)
			s += f.bundle.K("lang.period")
			return s
		},
		Runner: func() actions.ActionResult {
			panic("undone")
			// return actions.ResponseClose
		},
	})
}

func (f *CardLogicFactory) DealMultiAreaDamage(damage, cnt uint32) {
	f.chain.pushBack(subLogic{
		Factor: func(s string) string {
			s += f.bundle.K("card.logic.deal_multi_area_damage", damage, cnt)
			s += f.bundle.K("lang.period")
			return s
		},
		Runner: func() actions.ActionResult {
			panic("undone")
			// return actions.ResponseClose
		},
	})
}

func (f *CardLogicFactory) Block(shield uint32) {
	f.chain.pushBack(subLogic{
		Factor: func(s string) string {
			s += f.bundle.K("card.logic.block", shield)
			s += f.bundle.K("lang.period")
			return s
		},
		Runner: func() actions.ActionResult {
			panic("undone")
			// return actions.ResponseClose
		},
	})
}

func (f *CardLogicFactory) MultiBlock(shield, cnt uint32) {
	f.chain.pushBack(subLogic{
		Factor: func(s string) string {
			s += f.bundle.K("card.logic.multi_block", shield, cnt)
			s += f.bundle.K("lang.period")
			return s
		},
		Runner: func() actions.ActionResult {
			panic("undone")
			// return actions.ResponseClose
		},
	})
}

func (f *CardLogicFactory) Draw(cnt uint32) {
	f.chain.pushBack(subLogic{
		Factor: func(s string) string {
			s += f.bundle.K("card.logic.draw", cnt)
			s += f.bundle.K("lang.period")
			return s
		},
		Runner: func() actions.ActionResult {
			panic("undone")
			// return actions.ResponseClose
		},
	})
}
