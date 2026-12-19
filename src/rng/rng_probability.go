package rng

import "math/rand/v2"

// ProbabilityBool 根据给定的几率生成 true, 否则 false
type ProbabilityBool struct {
	probability float64
	random      RandomFloat64
}

func (r *ProbabilityBool) GenerateNxt() bool {
	x := r.random.GenerateNxt()
	return x < r.probability
}

func (r *ProbabilityBool) SetSeed(seed uint64) {
	r.random = *NewRandomFloat64WithSeed(seed)
}

func NewProbabilityBool(probability float64) *ProbabilityBool {
	return NewProbabilityBoolWithSeed(probability, rand.Uint64())
}

func NewProbabilityBoolWithSeed(probability float64, seed uint64) *ProbabilityBool {
	source := rand.New(rand.NewPCG(seed, seed^seedMix))
	return &ProbabilityBool{
		probability: probability,
		random:      *newRandomFloat64(source),
	}
}

func (r *ProbabilityBool) SetProbability(p float64) {
	r.probability = p
}

func (r *ProbabilityBool) GetProbability() float64 {
	return r.probability
}

// 通过累计偏差修正判定阈值, 使实际生成频率更接近目标概率
// 偏差记录按目标概率推算的 true 数量与实际数量之差, 每轮以概率与偏差之和截断到 [0, 1] 作为阈值
// 生成 true 后偏差减小, 生成 false 后偏差增大, 因此不会出现长连的 true 或 false
// 各轮结果负相关, 不适合需要独立同分布样本的场景
type PseudoProbabilityBool struct {
	ProbabilityBool
	deviation float64
}

func (r *PseudoProbabilityBool) GenerateNxt() bool {
	threshold := r.GetEffectiveProbability()
	result := r.random.GenerateNxt() < threshold
	if result {
		r.deviation += r.probability - 1
	} else {
		r.deviation += r.probability
	}
	return result
}

func (r *PseudoProbabilityBool) SetSeed(seed uint64) {
	r.ProbabilityBool.SetSeed(seed)
	r.deviation = 0
}

func (r *PseudoProbabilityBool) SetProbability(p float64) {
	r.ProbabilityBool.SetProbability(p)
	r.deviation = 0
}

// 返回下一轮判定使用的阈值, 即概率与累计偏差之和截断到 [0, 1]
func (r *PseudoProbabilityBool) GetEffectiveProbability() float64 {
	return min(max(r.probability+r.deviation, 0), 1)
}

func NewPseudoProbabilityBool(probability float64) *PseudoProbabilityBool {
	return NewPseudoProbabilityBoolWithSeed(probability, rand.Uint64())
}

func NewPseudoProbabilityBoolWithSeed(probability float64, seed uint64) *PseudoProbabilityBool {
	return &PseudoProbabilityBool{
		ProbabilityBool: *NewProbabilityBoolWithSeed(probability, seed),
	}
}
