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
