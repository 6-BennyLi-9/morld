package rng

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"

	"github.com/6-BennyLi-9/morld/src/utils"
)

// 继承自 [utils.Generator]
type RandomGenerator[T any] interface {
	utils.Generator[T]
	SetSeed(seed uint64)
}

const seedMix uint64 = 0x9e3779b97f4a7c15

// 生成 [min, max) 区间内整数
type RangedRandomInt32 struct {
	min    int32
	max    int32
	span   int32
	random *rand.Rand
}

// 生成完整 int32 区间内的整数
type RandomInt32 struct {
	random *rand.Rand
}

var _ RandomGenerator[int32] = (*RandomInt32)(nil)

// 创建一个使用随机种子的 [RandomInt32]
func NewRandomInt32() *RandomInt32 {
	source := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return newRandomInt32(source)
}

// 创建一个使用固定种子的 [RandomInt32]
func NewRandomInt32WithSeed(seed uint64) *RandomInt32 {
	source := rand.New(rand.NewPCG(seed, seed^seedMix))
	return newRandomInt32(source)
}

func newRandomInt32(source *rand.Rand) *RandomInt32 {
	return &RandomInt32{
		random: source,
	}
}

func (r *RandomInt32) GenerateNxt() int32 {
	// 借用 uint32 的全部 32 位, 再按位模式转为 int32, 覆盖完整 int32 区间
	return int32(r.random.Uint32())
}

func (r *RandomInt32) SetSeed(seed uint64) {
	r.random = rand.New(rand.NewPCG(seed, seed^seedMix))
}

var _ RandomGenerator[int32] = (*RangedRandomInt32)(nil)

// NewRangRandomInt32 创建一个使用随机种子的 [RangedRandomInt32]
func NewRangedRandomInt32(min, max int32) *RangedRandomInt32 {
	source := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return newRandomInt(min, max, source)
}

// 创建一个使用固定种子的 [RangedRandomInt32]
// 相同种子与区间会产生相同的随机序列
func NewRangedRandomInt32WithSeed(min, max int32, seed uint64) *RangedRandomInt32 {
	source := rand.New(rand.NewPCG(seed, seed^seedMix))
	return newRandomInt(min, max, source)
}

func newRandomInt(min, max int32, source *rand.Rand) *RangedRandomInt32 {
	if max <= min {
		log.Fatal(fmt.Errorf("rng: invalid range [%d, %d): max must be greater than min", min, max))
	}

	// 用无符号运算避免 max-min 溢出; 区间跨度仍需在 int32 可表示范围内
	span := uint64(max) - uint64(min)
	if span > uint64(math.MaxInt32) {
		log.Fatal(fmt.Errorf("rng: range [%d, %d) is too large (shout be within int32)", min, max))
	}

	return &RangedRandomInt32{
		min:    min,
		max:    max,
		span:   int32(span),
		random: source,
	}
}

func (r *RangedRandomInt32) Min() int32 {
	return r.min
}

func (r *RangedRandomInt32) Max() int32 {
	return r.max
}

func (r *RangedRandomInt32) GenerateNxt() int32 {
	return r.min + int32(r.random.IntN(int(r.span)))
}

func (r *RangedRandomInt32) SetSeed(seed uint64) {
	if r == nil {
		panic("rng: nil RandomInt")
	}
	r.random = rand.New(rand.NewPCG(seed, seed^seedMix))
}

// 生成 [0.0, 1.0) 区间内的 float64 类型浮点数
type RandomFloat64 struct {
	random RangedRandomInt32
}

// 2 ^ (-10)
const probabilityBuf float64 = 0.0009765625

func (r *RandomFloat64) GenerateNxt() float64 {
	x := r.random.GenerateNxt()
	return float64(x) * probabilityBuf
}

func (r *RandomFloat64) SetSeed(seed uint64) {
	r.random = *NewRangedRandomInt32WithSeed(0, 1024, seed)
}

func NewRandomFloat64() *RandomFloat64 {
	source := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return newRandomFloat64(source)
}

func NewRandomFloat64WithSeed(seed uint64) *RandomFloat64 {
	source := rand.New(rand.NewPCG(seed, seed^seedMix))
	return newRandomFloat64(source)
}

func newRandomFloat64(source *rand.Rand) *RandomFloat64 {
	return &RandomFloat64{
		random: *newRandomInt(0, 1024, source),
	}
}
