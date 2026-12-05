package test

import (
	"math"
	"testing"

	"github.com/6-BennyLi-9/morld/internal/rng"
)

// 验证相同种子与区间会产生相同的随机序列
func TestProbabilityBoolDeterministicWithSeed(t *testing.T) {
	first := rng.NewProbabilityBoolWithSeed(0.777, 9)
	second := rng.NewProbabilityBoolWithSeed(0.777, 9)

	for i := 0; i < 100; i++ {
		if got, want := first.GenerateNxt(), second.GenerateNxt(); got != want {
			t.Fatalf("GenerateNxt() #%d = %t, want %t", i, got, want)
		}
	}
}

// 验证概率误差可以接受
func TestProbabilityBoolGenerateExactly(t *testing.T) {
	for i := 0.0; i < 1; i += 0.1 {
		generateExactlyAt(i, t)
	}
}

func generateExactlyAt(probability float64, t *testing.T) {
	random := rng.NewProbabilityBool(probability)

	true_cnt := 0

	for i := 0; i < 1024; i++ {
		if random.GenerateNxt() {
			true_cnt++
		}
	}

	actual := float64(true_cnt) / 1024.0
	delta := math.Abs(actual - probability)

	if delta > 1e-2 {
		t.Fatalf("cannot generate exactly at %f, got = %f, detla = %f", probability, actual, delta)
	}
}
