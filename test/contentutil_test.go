package test

import (
	"testing"

	content "github.com/6-BennyLi-9/morld/src/contentutil"
)

// 验证 FromGroup 按分组和名称生成国际化键
func TestFromGroup(t *testing.T) {
	def := content.FromGroup("screen", "title")
	if got, want := string(def.Name), "screen.title.name"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}
	if got, want := string(def.Desc), "screen.title.desc"; got != want {
		t.Errorf("Desc = %q, want %q", got, want)
	}
}
