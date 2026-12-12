package card

import "github.com/6-BennyLi-9/morld/internal/rng"

// Zone 表示卡牌当前所在的区域
type Zone uint8

const (
	// 抽牌堆
	DrawZone Zone = iota
	// 手牌
	HandZone
	// 弃牌堆
	DiscardZone
	// 消耗堆
	ExhaustZone
	// 卡组
	DeckZone
)

// mustPile 校验牌堆有效, 空指针属于调用错误, 直接 panic 以免空状态在运行时扩散
func mustPile(p *Pile) *Pile {
	if p == nil {
		panic("card: nil Pile")
	}
	return p
}

// mustDeck 校验持久牌组有效
func mustDeck(d *Deck) *Deck {
	if d == nil {
		panic("card: nil Deck")
	}
	return d
}

// mustPiles 校验战斗牌堆集合有效
func mustPiles(p *Piles) *Piles {
	if p == nil {
		panic("card: nil Piles")
	}
	return p
}

// shuffleIndex 把随机生成器输出的 int32 均匀映射到 [0, n)
func shuffleIndex(src rng.RandomGenerator[int32], n int) int {
	limit := ^uint32(0) / uint32(n) * uint32(n)
	for {
		v := uint32(src.GenerateNxt())
		if v < limit {
			return int(v % uint32(n))
		}
	}
}

// Pile 是一组有序卡牌, 切片末尾为堆顶
type Pile struct {
	zone  Zone
	cards []*Card
}

// NewPile 创建一个空牌堆
func NewPile(zone Zone) *Pile {
	return &Pile{zone: zone}
}

// Zone 返回牌堆所属区域
func (p *Pile) Zone() Zone {
	return mustPile(p).zone
}

// Len 返回牌堆中的卡牌数量
func (p *Pile) Len() int {
	return len(mustPile(p).cards)
}

// Cards 返回牌堆内容的副本, 从堆底到堆顶排列
func (p *Pile) Cards() []*Card {
	return append([]*Card(nil), mustPile(p).cards...)
}

// Clear 清空牌堆
func (p *Pile) Clear() {
	p = mustPile(p)
	p.cards = p.cards[:0]
}

// Add 把卡牌放到堆顶
func (p *Pile) Add(c *Card) {
	p.assertCard(c)
	p.cards = append(p.cards, c)
}

// AddBottom 把卡牌放到堆底
func (p *Pile) AddBottom(c *Card) {
	p.assertCard(c)
	p.cards = append([]*Card{c}, p.cards...)
}

// Peek 查看堆顶卡牌但不移除, 空牌堆返回 false
func (p *Pile) Peek() (*Card, bool) {
	p = mustPile(p)
	if len(p.cards) == 0 {
		return nil, false
	}
	return p.cards[len(p.cards)-1], true
}

// Pop 从堆顶取出卡牌, 空牌堆返回 false
func (p *Pile) Pop() (*Card, bool) {
	p = mustPile(p)
	if len(p.cards) == 0 {
		return nil, false
	}
	last := len(p.cards) - 1
	c := p.cards[last]
	p.cards[last] = nil
	p.cards = p.cards[:last]
	return c, true
}

// Take 按 UID 从牌堆任意位置取出卡牌
func (p *Pile) Take(uid UID) (*Card, bool) {
	p = mustPile(p)
	for i, c := range p.cards {
		if c.UID() != uid {
			continue
		}
		last := len(p.cards) - 1
		p.cards[i] = p.cards[last]
		p.cards[last] = nil
		p.cards = p.cards[:last]
		return c, true
	}
	return nil, false
}

// Contains 报告牌堆中是否存在指定 UID 的卡牌
func (p *Pile) Contains(uid UID) bool {
	for _, c := range mustPile(p).cards {
		if c.UID() == uid {
			return true
		}
	}
	return false
}

// Shuffle 用 Fisher-Yates 算法原地洗牌, 随机源复用 rng.RandomGenerator
func (p *Pile) Shuffle(random rng.RandomGenerator[int32]) {
	p = mustPile(p)
	if len(p.cards) < 2 {
		return
	}
	if random == nil {
		random = rng.NewRandomInt32()
	}
	for i := len(p.cards) - 1; i > 0; i-- {
		j := shuffleIndex(random, i+1)
		p.cards[i], p.cards[j] = p.cards[j], p.cards[i]
	}
}

// MoveAllTo 把全部卡牌按原顺序移动到目标牌堆, 返回移动张数
func (p *Pile) MoveAllTo(dst *Pile) int {
	p = mustPile(p)
	if dst == nil {
		panic("card: nil destination Pile")
	}
	if p == dst || len(p.cards) == 0 {
		return 0
	}
	n := len(p.cards)
	dst.cards = append(dst.cards, p.cards...)
	p.Clear()
	return n
}

func (p *Pile) assertCard(c *Card) {
	mustPile(p)
	if c == nil {
		panic("card: nil Card")
	}
}

// Deck 是战斗之间持久保存的牌组, 不参与战斗内的牌堆流转
type Deck struct {
	cards []*Card
}

// NewDeck 用给定卡牌创建牌组
func NewDeck(cards ...*Card) *Deck {
	d := &Deck{}
	for _, c := range cards {
		d.Add(c)
	}
	return d
}

// Add 加入一张卡牌
func (d *Deck) Add(c *Card) {
	mustDeck(d)
	if c == nil {
		panic("card: nil Card")
	}
	d.cards = append(d.cards, c)
}

// Remove 按 UID 移除一张卡牌
func (d *Deck) Remove(uid UID) (*Card, bool) {
	d = mustDeck(d)
	for i, c := range d.cards {
		if c.UID() != uid {
			continue
		}
		last := len(d.cards) - 1
		d.cards[i] = d.cards[last]
		d.cards[last] = nil
		d.cards = d.cards[:last]
		return c, true
	}
	return nil, false
}

// Cards 返回牌组内容的副本
func (d *Deck) Cards() []*Card {
	return append([]*Card(nil), mustDeck(d).cards...)
}

// Len 返回牌组中的卡牌数量
func (d *Deck) Len() int {
	return len(mustDeck(d).cards)
}

// Contains 报告牌组中是否存在指定 UID 的卡牌
func (d *Deck) Contains(uid UID) bool {
	for _, c := range mustDeck(d).cards {
		if c.UID() == uid {
			return true
		}
	}
	return false
}

// Clone 复制牌组并为每张卡分配新的 UID
func (d *Deck) Clone() *Deck {
	d = mustDeck(d)
	cloned := NewDeck()
	for _, c := range d.Cards() {
		cloned.Add(c.Clone())
	}
	return cloned
}

// Piles 管理战斗中的抽牌堆, 手牌, 弃牌堆和消耗堆
type Piles struct {
	DrawPile    *Pile
	HandPile    *Pile
	DiscardPile *Pile
	ExhaustPile *Pile
	random      rng.RandomGenerator[int32]
}

// NewPiles 从牌组的克隆创建战斗牌堆并洗入抽牌堆, 拒绝空牌组
func NewPiles(deck *Deck, random rng.RandomGenerator[int32]) *Piles {
	mustDeck(deck)
	if random == nil {
		random = rng.NewRandomInt32()
	}
	p := &Piles{
		DrawPile:    NewPile(DrawZone),
		HandPile:    NewPile(HandZone),
		DiscardPile: NewPile(DiscardZone),
		ExhaustPile: NewPile(ExhaustZone),
		random:      random,
	}
	for _, c := range deck.Cards() {
		p.DrawPile.Add(c.Clone())
	}
	p.DrawPile.Shuffle(p.random)
	return p
}

// Pile 返回指定区域的战斗牌堆, 持久牌组区域没有对应牌堆
func (p *Piles) Pile(zone Zone) (*Pile, bool) {
	mustPiles(p)
	switch zone {
	case DrawZone:
		return p.DrawPile, true
	case HandZone:
		return p.HandPile, true
	case DiscardZone:
		return p.DiscardPile, true
	case ExhaustZone:
		return p.ExhaustPile, true
	default:
		return nil, false
	}
}

// Total 返回四个战斗牌堆中的卡牌总数
func (p *Piles) Total() int {
	p = mustPiles(p)
	return p.DrawPile.Len() + p.HandPile.Len() + p.DiscardPile.Len() + p.ExhaustPile.Len()
}

// DrawOne 抽一张牌, 抽牌堆空时自动把弃牌堆洗回, 两堆都空时返回 false
func (p *Piles) DrawOne() (*Card, bool) {
	p = mustPiles(p)
	p.ensureDraw()
	c, ok := p.DrawPile.Pop()
	if !ok {
		return nil, false
	}
	p.HandPile.Add(c)
	return c, true
}

// Draw 最多抽 n 张牌, 返回本次实际抽到的卡牌
func (p *Piles) Draw(n int) []*Card {
	mustPiles(p)
	drawn := make([]*Card, 0, max(n, 0))
	for i := 0; i < n; i++ {
		c, ok := p.DrawOne()
		if !ok {
			break
		}
		drawn = append(drawn, c)
	}
	return drawn
}

// Discard 把手牌中的一张牌移入弃牌堆
func (p *Piles) Discard(uid UID) bool {
	p = mustPiles(p)
	c, ok := p.HandPile.Take(uid)
	if !ok {
		return false
	}
	p.DiscardPile.Add(c)
	return true
}

// Play 把手牌中的一张牌移出手牌, 按 Exhaust 关键词决定进入消耗堆或弃牌堆
func (p *Piles) Play(uid UID) (Zone, bool) {
	p = mustPiles(p)
	c, ok := p.HandPile.Take(uid)
	if !ok {
		return DeckZone, false
	}
	if c.HasKeyword(KeywordExhaust) {
		p.ExhaustPile.Add(c)
		return ExhaustZone, true
	}
	p.DiscardPile.Add(c)
	return DiscardZone, true
}

// Exhaust 把卡牌从手牌, 抽牌堆或弃牌堆移入消耗堆
func (p *Piles) Exhaust(uid UID) bool {
	p = mustPiles(p)
	for _, src := range []*Pile{p.HandPile, p.DrawPile, p.DiscardPile} {
		if c, ok := src.Take(uid); ok {
			p.ExhaustPile.Add(c)
			return true
		}
	}
	return false
}

// DiscardHand 弃掉手牌中未保留的卡牌, Retain 卡牌留在手中, 返回弃牌张数
func (p *Piles) DiscardHand() int {
	p = mustPiles(p)
	kept := p.HandPile.cards[:0]
	discarded := 0
	for _, c := range p.HandPile.cards {
		if c.HasKeyword(KeywordRetain) {
			kept = append(kept, c)
			continue
		}
		p.DiscardPile.Add(c)
		discarded++
	}
	for i := len(kept); i < len(p.HandPile.cards); i++ {
		p.HandPile.cards[i] = nil
	}
	p.HandPile.cards = kept
	return discarded
}

// Reshuffle 把弃牌堆全部洗入抽牌堆, 返回移动张数
func (p *Piles) Reshuffle() int {
	p = mustPiles(p)
	n := p.DiscardPile.MoveAllTo(p.DrawPile)
	if n > 0 {
		p.DrawPile.Shuffle(p.random)
	}
	return n
}

// Move 把卡牌从当前战斗牌堆移到目标区域
func (p *Piles) Move(uid UID, to Zone) bool {
	p = mustPiles(p)
	dst, ok := p.Pile(to)
	if !ok {
		return false
	}
	for _, src := range []*Pile{p.HandPile, p.DrawPile, p.DiscardPile, p.ExhaustPile} {
		if c, ok := src.Take(uid); ok {
			dst.Add(c)
			return true
		}
	}
	return false
}

// AddToDraw 把新生成的卡牌放入抽牌堆顶
func (p *Piles) AddToDraw(c *Card) { mustPiles(p).DrawPile.Add(c) }

// AddToHand 把新生成的卡牌放入手牌
func (p *Piles) AddToHand(c *Card) { mustPiles(p).HandPile.Add(c) }

func (p *Piles) ensureDraw() {
	if p.DrawPile.Len() > 0 || p.DiscardPile.Len() == 0 {
		return
	}
	p.DiscardPile.MoveAllTo(p.DrawPile)
	p.DrawPile.Shuffle(p.random)
}
