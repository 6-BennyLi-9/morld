package test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/6-BennyLi-9/morld/src/contentutil/i18n"
	"github.com/6-BennyLi-9/morld/src/morld"
)

// 构造一个包含指定标题数量的语言包
func titleBundle(t *testing.T, count string, titles map[string]string) *i18n.Bundle {
	t.Helper()
	messages := map[string]string{"app.title.count": count}
	for k, v := range titles {
		messages[k] = v
	}
	data, err := json.Marshal(messages)
	if err != nil {
		t.Fatalf("marshal locale: %v", err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "en-US.json"), data, 0644); err != nil {
		t.Fatalf("write locale file: %v", err)
	}
	bundle, err := i18n.Load(dir, "en-US")
	if err != nil {
		t.Fatalf("load locale: %v", err)
	}
	return bundle
}

// 验证 RandTitle 在标题数量为 1 时返回唯一标题
func TestRandTitleSingle(t *testing.T) {
	bundle := titleBundle(t, "1", map[string]string{"app.title.1": "Only Title"})
	for i := 0; i < 10; i++ {
		got, err := morld.RandTitle(*bundle)
		if err != nil {
			t.Fatalf("RandTitle() error = %v", err)
		}
		if got != "Only Title" {
			t.Errorf("RandTitle() = %q, want %q", got, "Only Title")
		}
	}
}

// 验证 RandTitle 能从多个标题中覆盖全部候选
func TestRandTitleCoverage(t *testing.T) {
	titles := map[string]string{
		"app.title.1": "First",
		"app.title.2": "Second",
		"app.title.3": "Third",
	}
	expected := map[string]bool{"First": true, "Second": true, "Third": true}
	bundle := titleBundle(t, "3", titles)

	seen := make(map[string]bool)
	for i := 0; i < 300; i++ {
		got, err := morld.RandTitle(*bundle)
		if err != nil {
			t.Fatalf("RandTitle() error = %v", err)
		}
		if !expected[got] {
			t.Errorf("RandTitle() = %q, want one of the configured titles", got)
		}
		seen[got] = true
	}
	if len(seen) != len(expected) {
		t.Errorf("RandTitle() covered %d titles, want %d", len(seen), len(expected))
	}
}

// 验证标题数量非法时 RandTitle 返回错误占位符
func TestRandTitleInvalidCount(t *testing.T) {
	bundle := titleBundle(t, "not-a-number", nil)
	got, err := morld.RandTitle(*bundle)
	if err == nil {
		t.Error("RandTitle() with invalid count should return an error")
	}
	if got != "ERR" {
		t.Errorf("RandTitle() = %q, want %q", got, "ERR")
	}
}
