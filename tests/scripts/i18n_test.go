package scripts

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/6-BennyLi-9/morld/src/contentutil/i18n"
	"github.com/6-BennyLi-9/morld/tests"
)

// 验证语言包加载, 文案查找, 格式化, 回退与语言切换
func TestI18nBundle(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"en-US.json": `{"hello":"Hello","greeting":"Hi, %s","count":"%d items"}`,
		"zh-CN.json": `{"hello":"Hello from zh-CN"}`,
	}
	for name, content := range files {
		tests.AssertNoErr(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0644), "write locale file %s", name)
	}

	bundle, err := i18n.Load(dir, "en-US")
	tests.AssertNoErr(t, err, "i18n.Load()")
	tests.AssertEq(t, bundle.Language(), "en-US", "Language()")
	tests.AssertDeepEq(t, bundle.Languages(), []string{"en-US", "zh-CN"}, "Languages()")
	tests.AssertEq(t, bundle.T("hello"), "Hello", "T(hello)")
	tests.AssertEq(t, bundle.T("greeting", "world"), "Hi, world", "T(greeting)")
	tests.AssertEq(t, bundle.T("count", 3), "3 items", "T(count)")
	tests.AssertEq(t, bundle.T("missing"), "missing", "T(missing) should return the key itself")

	tests.AssertNoErr(t, bundle.SetLanguage("zh-CN"), "SetLanguage(zh-CN)")
	tests.AssertEq(t, bundle.T("hello"), "Hello from zh-CN", "T(hello) after switch")
	tests.AssertEq(t, bundle.T("greeting", "world"), "Hi, world", "T(greeting) after switch should fall back to default language")
	tests.AssertEq(t, bundle.NextLanguage(), "en-US", "NextLanguage()")
	tests.AssertErr(t, bundle.SetLanguage("fr"), "SetLanguage(fr) should fail")
}

// 验证默认语言缺失或目录不存在时加载失败
func TestI18nLoadErrors(t *testing.T) {
	_, err := i18n.Load(filepath.Join(t.TempDir(), "missing"), "en-US")
	tests.AssertErr(t, err, "loading a missing locale directory should fail")

	dir := t.TempDir()
	tests.AssertNoErr(t, os.WriteFile(filepath.Join(dir, "en-US.json"), []byte(`{"hello":"Hello"}`), 0644), "write locale file")
	_, err = i18n.Load(dir, "zh-CN")
	tests.AssertErr(t, err, "missing default locale file should fail")
}

// 验证项目自带的语言配置文件可以被正常读取
func TestProjectLocaleFiles(t *testing.T) {
	bundle, err := i18n.Load(filepath.Join("..", "..", "assets", "locale"), "zh-CN")
	tests.AssertNoErr(t, err, "load assets/locale")
	tests.AssertTrue(t, len(bundle.Languages()) >= 2, "locale file count = %d, want >= 2", len(bundle.Languages()))
	for _, key := range []string{
		"screen.test_title",
		"screen.test_message",
		"screen.test_args",
	} {
		tests.AssertFalse(t, bundle.T(key) == key, "default language should translate %q", key)
	}
}

// 验证 FromGroup 按分组和名称生成国际化键
func TestFromGroup(t *testing.T) {
	def := i18n.FromGroup("screen", "title")
	tests.AssertEq(t, string(def.Content("name")), "screen.title.name", "Name")
	tests.AssertEq(t, string(def.Content("desc")), "screen.title.desc", "Desc")
}
