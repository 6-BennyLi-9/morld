package scripts

import (
	"testing"

	"github.com/6-BennyLi-9/morld/morld_tests"
	"github.com/6-BennyLi-9/morld/src/rng"
)

// 验证 GenerateNxt 生成的值始终落在 [Min(), Max()) 区间内
// 并在多次采样后覆盖该区间的全部可生成值
func TestRandomIntGenerateNxtInRange(t *testing.T) {
	random := rng.NewRangedRandomInt32WithSeed(-3, 4, 42)

	seen := make(map[int32]bool)
	for range 1000 {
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

	for i := range 100 {
		morld_tests.AssertEq(t, first.GenerateNxt(), second.GenerateNxt(), "GenerateNxt() #%d", i)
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
		morld_tests.AssertEq(t, first.GenerateNxt(), expected, "GenerateNxt() #%d", i)
	}
}

// 验证 Resize 会更新区间, 并且后续生成值都落在新区间内
func TestRandomIntResize(t *testing.T) {
	random := rng.NewRangedRandomInt32WithSeed(-3, 4, 42)
	random.Resize(10, 13)

	morld_tests.AssertEq(t, random.Min(), int32(10), "Min()")
	morld_tests.AssertEq(t, random.Max(), int32(13), "Max()")

	seen := make(map[int32]bool)
	for range 100 {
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

	for range 5 {
		random.GenerateNxt()
	}
	random.Resize(1000, 2000)
	for range 5 {
		fresh.GenerateNxt()
	}

	for i := range 20 {
		morld_tests.AssertEq(t, random.GenerateNxt(), fresh.GenerateNxt(), "GenerateNxt() #%d", i)
	}
}
