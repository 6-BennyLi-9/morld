package test

import (
	"testing"

	"github.com/6-BennyLi-9/morld/internal/rng"
)

// 验证 GenerateNxt 的采样能覆盖正负两侧及完整 int32 的高低位, 不受区间参数限制
func TestRandomInt32CoversFullRange(t *testing.T) {
	random := rng.NewRandomInt32WithSeed(42)

	var hasNegative, hasPositive, hasHighBit bool
	for i := 0; i < 10000; i++ {
		got := random.GenerateNxt()
		if got < 0 {
			hasNegative = true
		}
		if got > 0 {
			hasPositive = true
		}
		if uint32(got)>>31 == 1 {
			hasHighBit = true
		}
	}

	if !hasNegative || !hasPositive || !hasHighBit {
		t.Fatalf("GenerateNxt() samples did not cover the full int32 range: negative=%t positive=%t highBit=%t", hasNegative, hasPositive, hasHighBit)
	}
}

// 验证相同种子会产生相同的随机序列
func TestRandomInt32DeterministicWithSeed(t *testing.T) {
	first := rng.NewRandomInt32WithSeed(7)
	second := rng.NewRandomInt32WithSeed(7)

	for i := 0; i < 100; i++ {
		if got, want := first.GenerateNxt(), second.GenerateNxt(); got != want {
			t.Fatalf("GenerateNxt() #%d = %d, want %d", i, got, want)
		}
	}
}

// 验证 SetSeed 能把生成器重置到指定种子对应的随机序列
func TestRandomInt32SetSeed(t *testing.T) {
	first := rng.NewRandomInt32WithSeed(1)
	second := rng.NewRandomInt32WithSeed(2)

	want := make([]int32, 20)
	for i := range want {
		want[i] = second.GenerateNxt()
	}

	first.SetSeed(2)
	for i, expected := range want {
		if got := first.GenerateNxt(); got != expected {
			t.Fatalf("GenerateNxt() #%d = %d, want %d", i, got, expected)
		}
	}
}
