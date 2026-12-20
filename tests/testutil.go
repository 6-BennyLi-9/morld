package tests

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// 比较实际值与期望值
func AssertEq[T comparable](t *testing.T, got, want T, name string, args ...any) {
	t.Helper()
	assert(t, got == want, name, args, "got %v, want %v", got, want)
}

// 要求错误为 nil, 失败时终止测试以避免后续使用无效值
func AssertNoErr(t *testing.T, err error, name string, args ...any) {
	t.Helper()
	require(t, err == nil, name, args, "got error %v, want nil", err)
}

// 要求错误非 nil
func AssertErr(t *testing.T, err error, name string, args ...any) {
	t.Helper()
	assert(t, err != nil, name, args, "got nil error, want an error")
}

// 要求错误匹配指定目标
func AssertErrorIs(t *testing.T, err, target error, name string, args ...any) {
	t.Helper()
	assert(t, errors.Is(err, target), name, args, "got error %v, want %v", err, target)
}

// 要求值为 nil
func AssertNil(t *testing.T, got any, name string, args ...any) {
	t.Helper()
	assert(t, isNil(got), name, args, "got %v, want nil", got)
}

// 要求值非 nil
func AssertNotNil(t *testing.T, got any, name string, args ...any) {
	t.Helper()
	assert(t, !isNil(got), name, args, "got nil, want non-nil")
}

// 要求布尔值为 true
func AssertTrue(t *testing.T, got bool, name string, args ...any) {
	t.Helper()
	assert(t, got, name, args, "got false, want true")
}

// 要求布尔值为 false
func AssertFalse(t *testing.T, got bool, name string, args ...any) {
	t.Helper()
	assert(t, !got, name, args, "got true, want false")
}

// 要求字符串包含子串
func AssertContains(t *testing.T, s, sub string, name string, args ...any) {
	t.Helper()
	assert(t, strings.Contains(s, sub), name, args, "got %q, want to contain %q", s, sub)
}

// 要求字符串以指定前缀开头
func AssertHasPrefix(t *testing.T, s, prefix string, name string, args ...any) {
	t.Helper()
	assert(t, strings.HasPrefix(s, prefix), name, args, "got %q, want prefix %q", s, prefix)
}

// 要求字符串以指定后缀结尾
func AssertHasSuffix(t *testing.T, s, suffix string, name string, args ...any) {
	t.Helper()
	assert(t, strings.HasSuffix(s, suffix), name, args, "got %q, want suffix %q", s, suffix)
}

// 要求两个值深度相等
func AssertDeepEq(t *testing.T, got, want any, name string, args ...any) {
	t.Helper()
	assert(t, reflect.DeepEqual(got, want), name, args, "got %v, want %v", got, want)
}

// 统一输出断言失败信息, 前半段为用例标识, 后半段为差异描述
func assert(t *testing.T, ok bool, name string, args []any, format string, values ...any) {
	t.Helper()
	_ = report(t, ok, name, args, format, values...)
}

// 与 [assert] 相同, 但失败时终止测试
func require(t *testing.T, ok bool, name string, args []any, format string, values ...any) {
	t.Helper()
	if report(t, ok, name, args, format, values...) {
		t.FailNow()
	}
}

// 输出失败信息并返回是否发生了失败
func report(t *testing.T, ok bool, name string, args []any, format string, values ...any) bool {
	t.Helper()
	if ok {
		return false
	}
	detail := fmt.Sprintf(format, values...)
	if name == "" {
		t.Errorf("%s", detail)
		return true
	}
	t.Errorf("%s: %s", fmt.Sprintf(name, args...), detail)
	return true
}

// 判断任意值是否为 nil, 覆盖带类型的 nil 指针与接口
func isNil(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}
