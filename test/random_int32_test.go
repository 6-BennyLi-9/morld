package test

import (
	"math"
	"testing"

	"github.com/6-BennyLi-9/morld/internal/rng"
)

// 验证 GenerateNxt 生成的值始终落在 [Min(), Max()) 区间内
// 并在多次采样后覆盖该区间的全部可生成值
func TestRandomIntGenerateNxtInRange(t *testing.T) {
	random, err := rng.NewRandomIntWithSeed(-3, 4, 42)
	if err != nil {
		t.Fatalf("NewRandomIntWithSeed() error = %v", err)
	}

	seen := make(map[int32]bool)
	for i := 0; i < 1000; i++ {
		got := random.GenerateNxt()
		if got < random.Min() || got >= random.Max() {
			t.Fatalf("GenerateNxt() = %d, want [%d, %d)", got, random.Min(), random.Max())
		}
		seen[got] = true
	}

	for value := random.Min(); value < random.Max(); value++ {
		if !seen[value] {
			t.Errorf("value %d was never generated", value)
		}
	}
}

// 验证相同种子与区间会产生相同的随机序列
func TestRandomIntDeterministicWithSeed(t *testing.T) {
	first, err := rng.NewRandomIntWithSeed(1, 100, 7)
	if err != nil {
		t.Fatalf("NewRandomIntWithSeed() error = %v", err)
	}
	second, err := rng.NewRandomIntWithSeed(1, 100, 7)
	if err != nil {
		t.Fatalf("NewRandomIntWithSeed() error = %v", err)
	}

	for i := 0; i < 100; i++ {
		if got, want := first.GenerateNxt(), second.GenerateNxt(); got != want {
			t.Fatalf("GenerateNxt() #%d = %d, want %d", i, got, want)
		}
	}
}

// 验证 SetSeed 能把生成器重置到指定种子对应的随机序列
func TestRandomIntSetSeed(t *testing.T) {
	first, err := rng.NewRandomIntWithSeed(0, 10, 1)
	if err != nil {
		t.Fatalf("NewRandomIntWithSeed() error = %v", err)
	}
	second, err := rng.NewRandomIntWithSeed(0, 10, 2)
	if err != nil {
		t.Fatalf("NewRandomIntWithSeed() error = %v", err)
	}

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

// 验证构造器会拒绝相等、反向以及跨度超过 int32 范围的区间
func TestRandomIntInvalidRange(t *testing.T) {
	tests := []struct {
		min int32
		max int32
	}{
		{min: 0, max: 0},
		{min: 1, max: 0},
		{min: math.MinInt32, max: math.MaxInt32},
	}

	for _, tt := range tests {
		if _, err := rng.NewRandomInt(tt.min, tt.max); err == nil {
			t.Errorf("NewRandomInt(%d, %d) error = nil, want non-nil", tt.min, tt.max)
		}
	}
}
