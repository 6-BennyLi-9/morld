package morld_tests

import (
	"fmt"
	"testing"
)

// 判断实际值是否与期望值相等, 不相等时以 t.Errorf 报告失败
func AssertEq[T comparable](t *testing.T, got, want T, name string, args ...any) {
	t.Helper()
	if got == want {
		return
	}
	if name == "" {
		t.Errorf("got %v, want %v", got, want)
		return
	}
	t.Errorf("%s: got %v, want %v", fmt.Sprintf(name, args...), got, want)
}
