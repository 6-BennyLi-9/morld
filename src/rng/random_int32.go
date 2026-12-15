package rng

import "math/rand/v2"

// RandomInt32 生成完整 int32 区间内的整数
type RandomInt32 struct {
	random *rand.Rand
}

var _ RandomGenerator[int32] = (*RandomInt32)(nil)

// NewRandomInt32 创建一个使用随机种子的 RandomInt32
func NewRandomInt32() *RandomInt32 {
	source := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	return newRandomInt32(source)
}

// NewRandomInt32WithSeed 创建一个使用固定种子的 RandomInt32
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
	if r == nil {
		panic("rng: nil RandomInt32")
	}
	if r.random == nil {
		panic("rng: RandomInt32 not initialized; use NewRandomInt32 or NewRandomInt32WithSeed")
	}
	// 借用 uint32 的全部 32 位, 再按位模式转为 int32, 覆盖完整 int32 区间
	return int32(r.random.Uint32())
}

func (r *RandomInt32) SetSeed(seed uint64) {
	if r == nil {
		panic("rng: nil RandomInt32")
	}
	r.random = rand.New(rand.NewPCG(seed, seed^seedMix))
}
