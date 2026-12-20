package scripts

import (
	"math"
	"testing"

	"github.com/6-BennyLi-9/morld/src/rng"
	"github.com/6-BennyLi-9/morld/tests"
)

// 验证相同种子与区间会产生相同的随机序列
func TestProbabilityBoolDeterministicWithSeed(t *testing.T) {
	first := rng.NewProbabilityBoolWithSeed(0.777, 9)
	second := rng.NewProbabilityBoolWithSeed(0.777, 9)

	for i := range 100 {
		tests.AssertEq(t, first.GenerateNxt(), second.GenerateNxt(), "GenerateNxt() #%d", i)
	}
}

// 验证生成频率与目标概率的偏差在容差内
func TestProbabilityBoolGenerateExactly(t *testing.T) {
	for i := 0.0; i < 1; i += 0.1 {
		random := rng.NewProbabilityBool(i)
		generateExactlyAt(t, *random)
	}
}

// 验证更改概率后生成频率仍符合目标概率
func TestProbabilityBoolSetProbability(t *testing.T) {
	random := rng.NewProbabilityBool(0)
	for i := 0.0; i < 1; i += 0.1 {
		random.SetProbability(i)
		generateExactlyAt(t, *random)
	}
}

const tolerance float64 = 0.075

func generateExactlyAt(t *testing.T, r rng.ProbabilityBool) {
	t.Helper()
	probability := r.GetProbability()
	trueCount := 0

	for range 4096 {
		if r.GenerateNxt() {
			trueCount++
		}
	}

	actual := float64(trueCount) / 4096.0
	delta := math.Abs(actual - probability)
	tests.AssertTrue(t, delta <= tolerance, "probability = %f, actual = %f, delta = %f, want <= %f", probability, actual, delta, tolerance)
}
