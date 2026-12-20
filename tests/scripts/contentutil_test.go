package scripts

import (
	"testing"

	"github.com/6-BennyLi-9/morld/morld_tests"
	content "github.com/6-BennyLi-9/morld/src/contentutil"
)

// 验证 FromGroup 按分组和名称生成国际化键
func TestFromGroup(t *testing.T) {
	def := content.FromGroup("screen", "title")
	morld_tests.AssertEq(t, string(def.Name), "screen.title.name", "Name")
	morld_tests.AssertEq(t, string(def.Desc), "screen.title.desc", "Desc")
}
