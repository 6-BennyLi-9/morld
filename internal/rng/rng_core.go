package rng

import (
	"fmt"
	"math"
	"math/rand/v2"
)

type RandomGenerator[T any] interface {
	//期望为迭代器模式
	GenerateNxt() T
	SetSeed(seed uint64)
}

const seedMix uint64 = 0x9e3779b97f4a7c15

// RandomInt32 生成 [min, max) 区间内整数的随机数生成器
type RandomInt32 struct {
	min    int32
	max    int32
	span   int32
	random *rand.Rand
}

var _ RandomGenerator[int32] = (*RandomInt32)(nil)

// NewRandomInt 创建一个使用随机种子的 RandomInt
func NewRandomInt(min, max int32) (*RandomInt32, error) {
	source := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return newRandomInt(min, max, source)
}

// NewRandomIntWithSeed 创建一个使用固定种子的 RandomInt
// 相同种子与区间会产生相同的随机序列。
func NewRandomIntWithSeed(min, max int32, seed uint64) (*RandomInt32, error) {
	source := rand.New(rand.NewPCG(seed, seed^seedMix))
	return newRandomInt(min, max, source)
}

func newRandomInt(min, max int32, source *rand.Rand) (*RandomInt32, error) {
	if max <= min {
		return nil, fmt.Errorf("rng: invalid range [%d, %d): max must be greater than min", min, max)
	}

	// 用无符号运算避免 max-min 溢出；区间跨度仍需在 int32 可表示范围内。
	span := uint64(max) - uint64(min)
	if span > uint64(math.MaxInt32) {
		return nil, fmt.Errorf("rng: range [%d, %d) is too large", min, max)
	}

	return &RandomInt32{
		min:    min,
		max:    max,
		span:   int32(span),
		random: source,
	}, nil
}

func (r *RandomInt32) Min() int32 {
	if r == nil {
		panic("rng: nil RandomInt")
	}
	return r.min
}

func (r *RandomInt32) Max() int32 {
	if r == nil {
		panic("rng: nil RandomInt")
	}
	return r.max
}

func (r *RandomInt32) GenerateNxt() int32 {
	if r == nil {
		panic("rng: nil RandomInt")
	}
	if r.random == nil {
		panic("rng: RandomInt not initialized; use NewRandomInt or NewRandomIntWithSeed")
	}
	return r.min + int32(r.random.IntN(int(r.span)))
}

func (r *RandomInt32) SetSeed(seed uint64) {
	if r == nil {
		panic("rng: nil RandomInt")
	}
	r.random = rand.New(rand.NewPCG(seed, seed^seedMix))
}
