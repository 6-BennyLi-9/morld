package scripts

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/6-BennyLi-9/morld/morld_tests"
	"github.com/6-BennyLi-9/morld/src/contentutil/i18n"
)

// 验证语言包加载, 文案查找, 格式化, 回退与语言切换
func TestI18nBundle(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"en-US.json": `{"hello":"Hello","greeting":"Hi, %s","count":"%d items"}`,
		"zh-CN.json": `{"hello":"Hello from zh-CN"}`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatalf("write locale file %s: %v", name, err)
		}
	}

	bundle, err := i18n.Load(dir, "en-US")
	if err != nil {
		t.Fatalf("i18n.Load() error = %v", err)
	}
	morld_tests.AssertEq(t, bundle.Language(), "en-US", "Language()")
	if got, want := bundle.Languages(), []string{"en-US", "zh-CN"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Languages() = %v, want %v", got, want)
	}
	morld_tests.AssertEq(t, bundle.T("hello"), "Hello", "T(hello)")
	morld_tests.AssertEq(t, bundle.T("greeting", "world"), "Hi, world", "T(greeting)")
	morld_tests.AssertEq(t, bundle.T("count", 3), "3 items", "T(count)")
	morld_tests.AssertEq(t, bundle.T("missing"), "missing", "T(missing) should return the key itself")

	if err := bundle.SetLanguage("zh-CN"); err != nil {
		t.Fatalf("SetLanguage(zh-CN) error = %v", err)
	}
	morld_tests.AssertEq(t, bundle.T("hello"), "Hello from zh-CN", "T(hello) after switch")
	morld_tests.AssertEq(t, bundle.T("greeting", "world"), "Hi, world", "T(greeting) after switch should fall back to default language")
	morld_tests.AssertEq(t, bundle.NextLanguage(), "en-US", "NextLanguage()")
	if err := bundle.SetLanguage("fr"); err == nil {
		t.Error("SetLanguage(fr) should return an error")
	}
}

// 验证默认语言缺失或目录不存在时加载失败
func TestI18nLoadErrors(t *testing.T) {
	if _, err := i18n.Load(filepath.Join(t.TempDir(), "missing"), "en-US"); err == nil {
		t.Error("loading a missing locale directory should return an error")
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "en-US.json"), []byte(`{"hello":"Hello"}`), 0644); err != nil {
		t.Fatalf("write locale file: %v", err)
	}
	if _, err := i18n.Load(dir, "zh-CN"); err == nil {
		t.Error("missing default locale file should return an error")
	}
}

// 验证项目自带的语言配置文件可以被正常读取
func TestProjectLocaleFiles(t *testing.T) {
	bundle, err := i18n.Load(filepath.Join("..", "..", "assets", "locale"), "zh-CN")
	if err != nil {
		t.Fatalf("load assets/locale: %v", err)
	}
	if len(bundle.Languages()) < 2 {
		t.Fatalf("locale file count = %d, want >= 2", len(bundle.Languages()))
	}
	for _, key := range []string{
		"screen.test_title",
		"screen.test_message",
		"screen.test_args",
	} {
		if got := bundle.T(key); got == key {
			t.Errorf("default language is missing test message %q", key)
		}
	}
}
