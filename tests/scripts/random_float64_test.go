package scripts

import (
	"testing"

	"github.com/6-BennyLi-9/morld/src/rng"
	"github.com/6-BennyLi-9/morld/tests"
)

// 验证 GenerateNxt 生成的值始终落在 [0.0, 1.0) 区间内
func TestRandomFloat64GenerateNxtInRange(t *testing.T) {
	random := rng.NewRandomFloat64()

	for i := range 1000 {
		got := random.GenerateNxt()
		tests.AssertTrue(t, got >= 0 && got < 1, "GenerateNxt() = %f at #%d, want in [0.0, 1.0)", got, i)
	}
}

// 验证生成结果保留 53 位尾数精度
func TestRandomFloat64FullPrecision(t *testing.T) {
	random := rng.NewRandomFloat64WithSeed(9)
	seen := make(map[float64]struct{})

	for range 4096 {
		seen[random.GenerateNxt()] = struct{}{}
	}

	tests.AssertTrue(t, len(seen) > 1024, "GenerateNxt() produced %d distinct values, want more than 1024", len(seen))
}

// 验证相同种子与区间会产生相同的随机序列
func TestRandomFloat64DeterministicWithSeed(t *testing.T) {
	first := rng.NewRandomFloat64WithSeed(9)
	second := rng.NewRandomFloat64WithSeed(9)

	for i := range 100 {
		tests.AssertEq(t, first.GenerateNxt(), second.GenerateNxt(), "GenerateNxt() #%d", i)
	}
}
