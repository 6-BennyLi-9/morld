package test

import (
	"math"
	"testing"

	"github.com/6-BennyLi-9/morld/src/rng"
)

// 验证相同种子会产生相同的随机序列
func TestPseudoProbabilityBoolDeterministicWithSeed(t *testing.T) {
	first := rng.NewPseudoProbabilityBoolWithSeed(0.777, 9)
	second := rng.NewPseudoProbabilityBoolWithSeed(0.777, 9)

	for i := range 1000 {
		if got, want := first.GenerateNxt(), second.GenerateNxt(); got != want {
			t.Fatalf("GenerateNxt() = %t at #%d, want %t", got, i, want)
		}
	}
}

// 验证任意前缀的实际频率与目标概率偏差小于 1/样本数
func TestPseudoProbabilityBoolFrequencyBound(t *testing.T) {
	for _, p := range []float64{0, 0.1, 0.3, 0.5, 0.777, 0.9, 1} {
		for seed := uint64(1); seed <= 64; seed++ {
			random := rng.NewPseudoProbabilityBoolWithSeed(p, seed)
			checkPseudoFrequency(t, random, p, 4096)
		}
	}
}

func checkPseudoFrequency(t *testing.T, random *rng.PseudoProbabilityBool, p float64, samples int) {
	t.Helper()
	trueCount := 0
	for n := 1; n <= samples; n++ {
		if random.GenerateNxt() {
			trueCount++
		}
		delta := math.Abs(float64(trueCount)/float64(n) - p)
		if bound := 1/float64(n) + 1e-12; delta > bound {
			t.Fatalf("frequency deviation = %f at n=%d, p=%f, want <= %f", delta, n, p, bound)
		}
	}
}

// 验证下一轮判定阈值始终落在 [0, 1] 内, 且初始阈值等于目标概率
func TestPseudoProbabilityBoolEffectiveProbabilityRange(t *testing.T) {
	for _, p := range []float64{0, 0.1, 0.5, 0.9, 1} {
		for seed := uint64(1); seed <= 8; seed++ {
			random := rng.NewPseudoProbabilityBoolWithSeed(p, seed)
			if got := random.GetEffectiveProbability(); got != p {
				t.Fatalf("GetEffectiveProbability() = %f, want %f", got, p)
			}
			for i := range 4096 {
				random.GenerateNxt()
				if got := random.GetEffectiveProbability(); got < 0 || got > 1 {
					t.Fatalf("GetEffectiveProbability() = %f at #%d, want in [0, 1]", got, i)
				}
			}
		}
	}
}

// 验证更改概率后偏差清零并重新收敛
func TestPseudoProbabilityBoolSetProbability(t *testing.T) {
	random := rng.NewPseudoProbabilityBoolWithSeed(0.9, 9)
	for range 100 {
		random.GenerateNxt()
	}

	random.SetProbability(0.25)
	if got := random.GetProbability(); got != 0.25 {
		t.Fatalf("GetProbability() = %f, want %f", got, 0.25)
	}
	if got := random.GetEffectiveProbability(); got != 0.25 {
		t.Fatalf("GetEffectiveProbability() = %f, want %f", got, 0.25)
	}
	checkPseudoFrequency(t, random, 0.25, 4096)
}

// 验证重设种子后偏差清零且随机序列从头复现
func TestPseudoProbabilityBoolSetSeed(t *testing.T) {
	random := rng.NewPseudoProbabilityBoolWithSeed(0.5, 9)
	reference := rng.NewPseudoProbabilityBoolWithSeed(0.5, 9)
	for range 100 {
		random.GenerateNxt()
	}

	random.SetSeed(9)
	if got := random.GetEffectiveProbability(); got != 0.5 {
		t.Fatalf("GetEffectiveProbability() = %f, want %f", got, 0.5)
	}
	for i := range 1000 {
		if got, want := random.GenerateNxt(), reference.GenerateNxt(); got != want {
			t.Fatalf("GenerateNxt() = %t at #%d after SetSeed, want %t", got, i, want)
		}
	}
}

// 验证概率为 0.5 时不会出现长连的 true 或 false
func TestPseudoProbabilityBoolSuppressesRuns(t *testing.T) {
	random := rng.NewPseudoProbabilityBoolWithSeed(0.5, 9)
	longestTrue, longestFalse := 0, 0
	runTrue, runFalse := 0, 0
	for range 10000 {
		if random.GenerateNxt() {
			runTrue++
			runFalse = 0
			longestTrue = max(longestTrue, runTrue)
		} else {
			runFalse++
			runTrue = 0
			longestFalse = max(longestFalse, runFalse)
		}
	}
	if longestTrue > 4 || longestFalse > 4 {
		t.Fatalf("longest runs = (%d, %d), want <= 4", longestTrue, longestFalse)
	}
}

// 验证小样本下伪随机实现的概率精度优于普通实现
func TestPseudoProbabilityBoolCloserThanPlain(t *testing.T) {
	const (
		samples = 64
		rounds  = 128
		p       = 0.777
	)
	var plainMax, pseudoMax float64
	for seed := uint64(1); seed <= rounds; seed++ {
		plain := rng.NewProbabilityBoolWithSeed(p, seed)
		pseudo := rng.NewPseudoProbabilityBoolWithSeed(p, seed)
		var plainCount, pseudoCount int
		for range samples {
			if plain.GenerateNxt() {
				plainCount++
			}
			if pseudo.GenerateNxt() {
				pseudoCount++
			}
		}
		plainMax = math.Max(plainMax, math.Abs(float64(plainCount)/samples-p))
		pseudoMax = math.Max(pseudoMax, math.Abs(float64(pseudoCount)/samples-p))
	}
	if pseudoMax >= 1/float64(samples) {
		t.Fatalf("pseudo max deviation = %f, want < %f", pseudoMax, 1/float64(samples))
	}
	if pseudoMax >= plainMax {
		t.Fatalf("pseudo max deviation = %f, plain max deviation = %f", pseudoMax, plainMax)
	}
}
