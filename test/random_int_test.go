package test

import (
	"math"
	"testing"

	"github.com/6-BennyLi-9/morld/internal/rng"
)

func TestRandomIntNextRandomInRange(t *testing.T) {
	random, err := rng.NewRandomIntWithSeed(-3, 4, 42)
	if err != nil {
		t.Fatalf("NewRandomIntWithSeed() error = %v", err)
	}

	seen := make(map[int32]bool)
	for i := 0; i < 1000; i++ {
		got := random.NextRandom()
		if got < random.Min() || got >= random.Max() {
			t.Fatalf("NextRandom() = %d, want [%d, %d)", got, random.Min(), random.Max())
		}
		seen[got] = true
	}

	for value := random.Min(); value < random.Max(); value++ {
		if !seen[value] {
			t.Errorf("value %d was never generated", value)
		}
	}
}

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
		if got, want := first.NextRandom(), second.NextRandom(); got != want {
			t.Fatalf("NextRandom() #%d = %d, want %d", i, got, want)
		}
	}
}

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
		want[i] = second.NextRandom()
	}

	first.SetSeed(2)
	for i, expected := range want {
		if got := first.NextRandom(); got != expected {
			t.Fatalf("NextRandom() #%d = %d, want %d", i, got, expected)
		}
	}
}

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
