package card

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/6-BennyLi-9/morld/internal/i18n"
)

// ID 是卡牌定义的稳定标识
type ID string

// UID 是卡牌实例的唯一标识
type UID uint64

var (
	typeNames       = []string{"unknown", "attack", "skill", "power", "curse", "status"}
	rarityNames     = []string{"unknown", "basic", "common", "uncommon", "rare", "special"}
	targetNames     = []string{"none", "self", "enemy", "all_enemies", "random_enemy", "all"}
	keywordNames    = []string{"unknown", "exhaust", "ethereal", "retain", "unplayable", "innate", "cost_x"}
	effectKindNames = []string{"unknown", "damage", "block", "draw", "energy", "apply_status", "heal", "lose_hp", "add_card", "discard"}
	zoneNames       = []string{"draw", "hand", "discard", "exhaust", "deck"}
)

// enumString 把枚举值映射为可读名称, 越界时回退到第一个名称
func enumString(v uint8, names []string) string {
	if int(v) < len(names) {
		return names[v]
	}
	return names[0]
}

// enumParse 把 JSON 中的名称解析为枚举值, zeroAllowed 控制是否接受第一个名称
func enumParse(text []byte, names []string, typeName string, zeroAllowed bool) (uint8, error) {
	for i, name := range names {
		if string(text) != name {
			continue
		}
		if i == 0 && !zeroAllowed {
			break
		}
		return uint8(i), nil
	}
	return 0, fmt.Errorf("card: unknown %s %q", typeName, text)
}

// String 返回区域的可读名称
func (z Zone) String() string { return enumString(uint8(z), zoneNames) }

func (z Zone) MarshalText() ([]byte, error) { return []byte(z.String()), nil }

func (z *Zone) UnmarshalText(text []byte) error {
	v, err := enumParse(text, zoneNames, "zone", true)
	if err != nil {
		return err
	}
	*z = Zone(v)
	return nil
}

// 特性
type MonoFeature struct {
	Name        i18n.BundleKey `json:"name"`
	Description i18n.BundleKey `json:"description"`
}

// Feature 表示一组可选特性, nil 表示没有附加特性
type Feature []MonoFeature

// NewFeature 由给定特性构造 Feature, 空列表返回 nil
func NewFeature(features ...MonoFeature) Feature {
	if len(features) == 0 {
		return nil
	}
	return append(Feature(nil), features...)
}

// Items 返回特性列表
func (f Feature) Items() []MonoFeature {
	return []MonoFeature(f)
}

// Len 返回特性数量
func (f Feature) Len() int {
	return len(f)
}

// Type 表示卡牌类型
type Type uint8

const (
	Attack Type = iota + 1
	Skill
	Power
	Curse
	Status
)

func (t Type) String() string { return enumString(uint8(t), typeNames) }

func (t Type) MarshalText() ([]byte, error) { return []byte(t.String()), nil }

func (t *Type) UnmarshalText(text []byte) error {
	v, err := enumParse(text, typeNames, "card type", false)
	if err != nil {
		return err
	}
	*t = Type(v)
	return nil
}

// 稀有度
type Rarity uint8

const (
	RarityBasic Rarity = iota + 1
	RarityCommon
	RarityUncommon
	RarityRare
	RaritySpecial
)

func (r Rarity) String() string { return enumString(uint8(r), rarityNames) }

func (r Rarity) MarshalText() ([]byte, error) { return []byte(r.String()), nil }

func (r *Rarity) UnmarshalText(text []byte) error {
	v, err := enumParse(text, rarityNames, "rarity", false)
	if err != nil {
		return err
	}
	*r = Rarity(v)
	return nil
}

// Target 表示卡牌需要选择的目标
type Target uint8

const (
	TargetNone Target = iota
	TargetSelf
	TargetEnemy
	TargetAllEnemies
	TargetRandomEnemy
	TargetAll
)

func (t Target) String() string { return enumString(uint8(t), targetNames) }

func (t Target) MarshalText() ([]byte, error) { return []byte(t.String()), nil }

func (t *Target) UnmarshalText(text []byte) error {
	v, err := enumParse(text, targetNames, "target", true)
	if err != nil {
		return err
	}
	*t = Target(v)
	return nil
}

// Keyword 表示影响结算或牌堆流向的关键词
type Keyword uint8

const (
	KeywordExhaust Keyword = iota + 1
	KeywordEthereal
	KeywordRetain
	KeywordUnplayable
	KeywordInnate
	KeywordCostX
)

func (k Keyword) String() string { return enumString(uint8(k), keywordNames) }

func (k Keyword) MarshalText() ([]byte, error) { return []byte(k.String()), nil }

func (k *Keyword) UnmarshalText(text []byte) error {
	v, err := enumParse(text, keywordNames, "keyword", false)
	if err != nil {
		return err
	}
	*k = Keyword(v)
	return nil
}

// EffectKind 表示效果种类, 结算时按此分派到具体系统
type EffectKind uint8

const (
	EffectDamage EffectKind = iota + 1
	EffectBlock
	EffectDraw
	EffectEnergy
	EffectApplyStatus
	EffectHeal
	EffectLoseHP
	EffectAddCard
	EffectDiscard
)

func (e EffectKind) String() string { return enumString(uint8(e), effectKindNames) }

func (e EffectKind) MarshalText() ([]byte, error) { return []byte(e.String()), nil }

func (e *EffectKind) UnmarshalText(text []byte) error {
	v, err := enumParse(text, effectKindNames, "effect kind", false)
	if err != nil {
		return err
	}
	*e = EffectKind(v)
	return nil
}

// Effect 描述一条可数据驱动的效果
type Effect struct {
	Kind   EffectKind `json:"kind"`
	Value  int        `json:"value,omitempty"`
	Times  int        `json:"times,omitempty"`
	Target Target     `json:"target,omitempty"`
	Status ID         `json:"status,omitempty"`
	Pile   Zone       `json:"pile,omitempty"`
}

// Count 返回效果重复次数, Times 为零或负数时按一次处理
func (e Effect) Count() int {
	if e.Times <= 0 {
		return 1
	}
	return e.Times
}

// Sources 是卡牌的静态定义, 同名卡牌共享一份定义
type Sources struct {
	ID          ID             `json:"id"`
	Name        i18n.BundleKey `json:"name"`
	Description i18n.BundleKey `json:"description"`
	Kind        Type           `json:"kind"`
	Rarity      Rarity         `json:"rarity,omitempty"`
	Cost        int            `json:"cost"`
	Target      Target         `json:"target,omitempty"`
	Keywords    []Keyword      `json:"keywords,omitempty"`
	Effects     []Effect       `json:"effects,omitempty"`
	Features    Feature        `json:"features,omitempty"`
}

// Registry 保存卡牌定义并按 ID 提供查询
type Registry struct {
	defs map[ID]*Sources
}

// mustRegistry 校验注册表有效, 空指针属于调用错误, 直接 panic 以免空状态在运行时扩散
func mustRegistry(r *Registry) *Registry {
	if r == nil {
		panic("card: nil Registry")
	}
	return r
}

// NewRegistry 用给定定义创建注册表, ID 重复时返回错误
func NewRegistry(defs ...*Sources) (*Registry, error) {
	r := &Registry{defs: make(map[ID]*Sources, len(defs))}
	for _, def := range defs {
		if err := r.Register(def); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Register 加入一张定义, 空指针, 空 ID, 缺名称, 非法类型或重复 ID 均返回错误
func (r *Registry) Register(def *Sources) error {
	mustRegistry(r)
	if def == nil {
		return fmt.Errorf("card: nil definition")
	}
	if def.ID == "" {
		return fmt.Errorf("card: empty definition id")
	}
	if def.Name == "" {
		return fmt.Errorf("card: empty definition name for %q", def.ID)
	}
	if def.Kind == 0 {
		return fmt.Errorf("card: invalid definition kind for %q", def.ID)
	}
	if _, exists := r.defs[def.ID]; exists {
		return fmt.Errorf("card: duplicate definition %q", def.ID)
	}
	r.defs[def.ID] = def
	return nil
}

// Def 返回指定 ID 的定义, 未注册时返回 false
func (r *Registry) Def(id ID) (*Sources, bool) {
	def, ok := mustRegistry(r).defs[id]
	return def, ok
}

// Cards 返回按 ID 排序的全部定义
func (r *Registry) Cards() []*Sources {
	r = mustRegistry(r)
	cards := make([]*Sources, 0, len(r.defs))
	for _, def := range r.defs {
		cards = append(cards, def)
	}
	sort.Slice(cards, func(i, j int) bool { return cards[i].ID < cards[j].ID })
	return cards
}

// Len 返回注册表中的定义数量
func (r *Registry) Len() int {
	return len(mustRegistry(r).defs)
}

// LoadFS 从 fsys 的 dir 目录读取所有 JSON 卡牌定义并注册, 目录使用斜杠分隔
// 每张卡牌一个文件, 与 i18n.LoadFS 的语言包组织方式保持一致
func (r *Registry) LoadFS(fsys fs.FS, dir string) error {
	mustRegistry(r)
	if fsys == nil {
		return fmt.Errorf("card: nil file system")
	}
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return fmt.Errorf("read card directory %q: %w", dir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(path.Ext(entry.Name()), ".json") {
			continue
		}
		file := path.Join(dir, entry.Name())
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return fmt.Errorf("read card file %q: %w", file, err)
		}
		var def Sources
		if err := json.Unmarshal(data, &def); err != nil {
			return fmt.Errorf("parse card file %q: %w", file, err)
		}
		if def.ID == "" {
			return fmt.Errorf("card file %q has no id", file)
		}
		if err := r.Register(&def); err != nil {
			return err
		}
	}
	return nil
}
