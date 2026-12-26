package scripts

import (
	"testing"

	content "github.com/6-BennyLi-9/morld/src/contentutil"
	"github.com/6-BennyLi-9/morld/tests"
)

// 验证 FromGroup 按分组和名称生成国际化键
func TestFromGroup(t *testing.T) {
	def := content.FromGroup("screen", "title")
	tests.AssertEq(t, string(def.Content("name")), "screen.title.name", "Name")
	tests.AssertEq(t, string(def.Content("desc")), "screen.title.desc", "Desc")
}
