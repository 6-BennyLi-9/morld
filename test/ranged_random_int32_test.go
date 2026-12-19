package test

import (
	"testing"

	"github.com/6-BennyLi-9/morld/src/rng"
)

// 验证 GenerateNxt 生成的值始终落在 [Min(), Max()) 区间内
// 并在多次采样后覆盖该区间的全部可生成值
func TestRandomIntGenerateNxtInRange(t *testing.T) {
	random := rng.NewRangedRandomInt32WithSeed(-3, 4, 42)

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
	first := rng.NewRangedRandomInt32WithSeed(1, 100, 7)
	second := rng.NewRangedRandomInt32WithSeed(1, 100, 7)

	for i := 0; i < 100; i++ {
		if got, want := first.GenerateNxt(), second.GenerateNxt(); got != want {
			t.Fatalf("GenerateNxt() #%d = %d, want %d", i, got, want)
		}
	}
}

// 验证 SetSeed 能把生成器重置到指定种子对应的随机序列
func TestRandomIntSetSeed(t *testing.T) {
	first := rng.NewRangedRandomInt32WithSeed(0, 10, 1)
	second := rng.NewRangedRandomInt32WithSeed(0, 10, 2)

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

// 验证 Resize 会更新区间, 并且后续生成值都落在新区间内
func TestRandomIntResize(t *testing.T) {
	random := rng.NewRangedRandomInt32WithSeed(-3, 4, 42)
	random.Resize(10, 13)

	if got, want := random.Min(), int32(10); got != want {
		t.Fatalf("Min() = %d, want %d", got, want)
	}
	if got, want := random.Max(), int32(13); got != want {
		t.Fatalf("Max() = %d, want %d", got, want)
	}

	seen := make(map[int32]bool)
	for i := 0; i < 100; i++ {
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

	random.Resize(20, 22)
	if got := random.GenerateNxt(); got < 20 || got >= 22 {
		t.Fatalf("GenerateNxt() after second Resize = %d, want [20, 22)", got)
	}
}

// 验证 Resize 只调整区间, 不会重置随机源的状态
func TestRandomIntResizePreservesState(t *testing.T) {
	random := rng.NewRangedRandomInt32WithSeed(0, 1000, 7)
	fresh := rng.NewRangedRandomInt32WithSeed(1000, 2000, 7)

	for i := 0; i < 5; i++ {
		random.GenerateNxt()
	}
	random.Resize(1000, 2000)
	for i := 0; i < 5; i++ {
		fresh.GenerateNxt()
	}

	for i := 0; i < 20; i++ {
		if got, want := random.GenerateNxt(), fresh.GenerateNxt(); got != want {
			t.Fatalf("GenerateNxt() #%d = %d, want %d", i, got, want)
		}
	}
}
