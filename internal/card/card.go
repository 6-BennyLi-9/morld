package card

import (
	"fmt"
	"sync/atomic"

	"github.com/6-BennyLi-9/morld/internal/i18n"
)

var nextUID atomic.Uint64

// mustCard 校验实例及其定义有效, 空实例属于调用错误, 直接 panic 以免空状态在运行时扩散
func mustCard(c *Card) *Card {
	if c == nil {
		panic("card: nil Card")
	}
	if c.def == nil {
		panic("card: nil definition in Card")
	}
	return c
}

// Card 是一张卡牌实例, 静态数据来自 Sources, 运行时状态独立于其他实例
type Card struct {
	uid     UID
	def     *Sources
	costMod int
}

// NewCard 基于定义创建实例并分配唯一 UID
func NewCard(def *Sources) *Card {
	if def == nil {
		panic("card: nil definition")
	}
	return &Card{uid: UID(nextUID.Add(1)), def: def}
}

// Clone 复制实例状态并分配新的 UID, 用于从持久牌组生成战斗牌堆
func (c *Card) Clone() *Card {
	c = mustCard(c)
	return &Card{
		uid:     UID(nextUID.Add(1)),
		def:     c.def,
		costMod: c.costMod,
	}
}

// UID 返回实例唯一标识
func (c *Card) UID() UID {
	return mustCard(c).uid
}

// Def 返回实例引用的静态定义
func (c *Card) Def() *Sources {
	return mustCard(c).def
}

// Cost 返回当前费用, 叠加运行时修正后下限为零
func (c *Card) Cost() int {
	c = mustCard(c)
	cost := c.def.Cost + c.costMod
	if cost < 0 {
		return 0
	}
	return cost
}

// ModifyCost 叠加运行时费用修正, 回合结束时可用 ResetCost 清除
func (c *Card) ModifyCost(delta int) {
	mustCard(c).costMod += delta
}

// ResetCost 清除运行时费用修正
func (c *Card) ResetCost() {
	mustCard(c).costMod = 0
}

// NameKey 返回卡名文案键
func (c *Card) NameKey() i18n.BundleKey {
	return mustCard(c).def.Name
}

// DescriptionKey 返回卡面描述文案键
func (c *Card) DescriptionKey() i18n.BundleKey {
	return mustCard(c).def.Description
}

// Name 用已加载的语言包渲染卡名, 复用 i18n.Bundle.K 的回退规则
func (c *Card) Name(locale *i18n.Bundle) string {
	c = mustCard(c)
	if locale == nil {
		panic("card: nil locale")
	}
	return locale.K(c.NameKey())
}

// Description 用已加载的语言包渲染卡面描述
func (c *Card) Description(locale *i18n.Bundle) string {
	c = mustCard(c)
	if locale == nil {
		panic("card: nil locale")
	}
	return locale.K(c.DescriptionKey())
}

// Kind 返回卡牌类型
func (c *Card) Kind() Type {
	return mustCard(c).def.Kind
}

// Target 返回目标选择方式
func (c *Card) Target() Target {
	return mustCard(c).def.Target
}

// Effects 返回生效的效果列表副本
func (c *Card) Effects() []Effect {
	return append([]Effect(nil), mustCard(c).def.Effects...)
}

// HasKeyword 报告卡牌是否具有指定关键词
func (c *Card) HasKeyword(keyword Keyword) bool {
	for _, k := range mustCard(c).def.Keywords {
		if k == keyword {
			return true
		}
	}
	return false
}

// String 返回便于日志输出的简短标识, 保持 nil 安全以免格式化日志时崩溃
func (c *Card) String() string {
	if c == nil {
		return "card<nil>"
	}
	if c.def == nil {
		return fmt.Sprintf("card#%d", c.uid)
	}
	return fmt.Sprintf("card#%d:%s", c.uid, c.def.ID)
}
