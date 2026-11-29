package rng

import (
	"fmt"
	"math"
	"math/rand/v2"
)

type RandomGenerator[T any] interface {
	//期望为迭代器模式
	NextRandom() T
	SetSeed(seed uint64)
}

const seedMix uint64 = 0x9e3779b97f4a7c15

// RandomInt 生成 [min, max) 区间内整数的随机数生成器
type RandomInt struct {
	min    int
	max    int
	span   int
	random *rand.Rand
}

var _ RandomGenerator[int] = (*RandomInt)(nil)

// NewRandomInt 创建一个使用随机种子的 RandomInt
func NewRandomInt(min, max int) (*RandomInt, error) {
	source := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return newRandomInt(min, max, source)
}

// NewRandomIntWithSeed 创建一个使用固定种子的 RandomInt
// 相同种子与区间会产生相同的随机序列。
func NewRandomIntWithSeed(min, max int, seed uint64) (*RandomInt, error) {
	source := rand.New(rand.NewPCG(seed, seed^seedMix))
	return newRandomInt(min, max, source)
}

func newRandomInt(min, max int, source *rand.Rand) (*RandomInt, error) {
	if max <= min {
		return nil, fmt.Errorf("rng: invalid range [%d, %d): max must be greater than min", min, max)
	}

	// 用无符号运算避免 max-min 溢出；区间跨度仍需在 int 可表示范围内。
	span := uint64(max) - uint64(min)
	if span > uint64(math.MaxInt) {
		return nil, fmt.Errorf("rng: range [%d, %d) is too large", min, max)
	}

	return &RandomInt{
		min:    min,
		max:    max,
		span:   int(span),
		random: source,
	}, nil
}

func (r *RandomInt) Min() int {
	if r == nil {
		panic("rng: nil RandomInt")
	}
	return r.min
}

func (r *RandomInt) Max() int {
	if r == nil {
		panic("rng: nil RandomInt")
	}
	return r.max
}

func (r *RandomInt) NextRandom() int {
	if r == nil {
		panic("rng: nil RandomInt")
	}
	if r.random == nil {
		panic("rng: RandomInt not initialized; use NewRandomInt or NewRandomIntWithSeed")
	}
	return r.min + r.random.IntN(r.span)
}

func (r *RandomInt) SetSeed(seed uint64) {
	if r == nil {
		panic("rng: nil RandomInt")
	}
	r.random = rand.New(rand.NewPCG(seed, seed^seedMix))
}
