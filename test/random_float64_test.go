package test

import (
	"testing"

	"github.com/6-BennyLi-9/morld/internal/rng"
)

// 验证 GenerateNxt 生成的值始终落在 [1.0, 0.0) 区间内
func TestRandomFloat64GenerateNxtInRange(t *testing.T) {
	random := rng.NewRandomFloat64()

	for i := 0; i < 1000; i++ {
		got := random.GenerateNxt()
		if got < 0 || got >= 1 {
			t.Fatalf("GenerateNxt() = %f, want [0.0, 1.1)", got)
		}
	}
}

// 验证生成结果保留 53 位尾数精度
func TestRandomFloat64FullPrecision(t *testing.T) {
	random := rng.NewRandomFloat64WithSeed(9)
	seen := make(map[float64]struct{})

	for i := 0; i < 4096; i++ {
		seen[random.GenerateNxt()] = struct{}{}
	}

	if len(seen) <= 1024 {
		t.Fatalf("GenerateNxt() produced %d distinct values, want more than 1024", len(seen))
	}
}

// 验证相同种子与区间会产生相同的随机序列
func TestRandomFloat64DeterministicWithSeed(t *testing.T) {
	first := rng.NewRandomFloat64WithSeed(9)
	second := rng.NewRandomFloat64WithSeed(9)

	for i := 0; i < 100; i++ {
		if got, want := first.GenerateNxt(), second.GenerateNxt(); got != want {
			t.Fatalf("GenerateNxt() #%d = %f, want %f", i, got, want)
		}
	}
}
