package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Bundle 保存已加载的语言包, 当前语言和默认语言
type Bundle struct {
	messages map[string]map[string]string
	order    []string
	current  string
	fallback string
}

type BundleKey string

// Load 从磁盘目录 dir 中读取所有 *.json 语言包, 并把 defaultLanguage 设为默认语言
func Load(dir, defaultLanguage string) (*Bundle, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve locale directory %q: %w", dir, err)
	}
	return LoadFS(os.DirFS(filepath.Dir(abs)), filepath.Base(abs), defaultLanguage)
}

// LoadFS 从 fsys 的 dir 目录中读取所有 *.json 语言包, dir 使用斜杠分隔
// 目录中没有任何语言包, 或默认语言包缺失时返回错误
func LoadFS(fsys fs.FS, dir, defaultLanguage string) (*Bundle, error) {
	if fsys == nil {
		return nil, fmt.Errorf("nil file system")
	}
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("read locale directory %q: %w", dir, err)
	}

	b := &Bundle{
		messages: make(map[string]map[string]string),
		fallback: defaultLanguage,
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(path.Ext(entry.Name()), ".json") {
			continue
		}

		lang := strings.TrimSuffix(entry.Name(), path.Ext(entry.Name()))
		data, err := fs.ReadFile(fsys, path.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read locale file %q: %w", entry.Name(), err)
		}

		var text map[string]string
		if err := json.Unmarshal(data, &text); err != nil {
			return nil, fmt.Errorf("parse locale file %q: %w", entry.Name(), err)
		}
		if len(text) == 0 {
			return nil, fmt.Errorf("locale file %q contains no messages", entry.Name())
		}

		b.messages[lang] = text
		b.order = append(b.order, lang)
	}
	if len(b.order) == 0 {
		return nil, fmt.Errorf("no JSON locale files in directory %q", dir)
	}
	if _, ok := b.messages[defaultLanguage]; !ok {
		return nil, fmt.Errorf("no locale file for default language %q", defaultLanguage)
	}

	sort.Strings(b.order)
	b.current = defaultLanguage
	return b, nil
}

// Languages 返回按语言标签排序的可用语言列表
func (b *Bundle) Languages() []string {
	return append([]string(nil), b.order...)
}

// Language 返回当前语言标签
func (b *Bundle) Language() string {
	return b.current
}

// HasLanguage 报告语言包是否已加载
func (b *Bundle) HasLanguage(lang string) bool {
	_, ok := b.messages[lang]
	return ok
}

// SetLanguage 切换当前语言; 语言包不存在时返回错误
func (b *Bundle) SetLanguage(lang string) error {
	if !b.HasLanguage(lang) {
		return fmt.Errorf("language %q is not loaded; available languages: %s", lang, strings.Join(b.order, ", "))
	}
	b.current = lang
	return nil
}

// NextLanguage 按语言标签顺序切换到下一种语言并返回新语言标签
func (b *Bundle) NextLanguage() string {
	for i, lang := range b.order {
		if lang == b.current {
			b.current = b.order[(i+1)%len(b.order)]
			return b.current
		}
	}
	return b.current
}

// T 返回 key 在当前语言下的文案; 可选参数会传给 fmt.Sprintf
// 当前语言缺少该 key 时会按主子标签和默认语言依次回退
func (b *Bundle) T(key string, args ...any) string {
	text := b.lookup(b.current, key)
	if text == "" {
		text = b.lookup(baseLanguage(b.current), key)
	}
	if text == "" {
		text = b.lookup(b.fallback, key)
	}
	if text == "" {
		text = key
	}
	if len(args) > 0 {
		return fmt.Sprintf(text, args...)
	}
	return text
}
func (b *Bundle) K(key BundleKey, args ...any) string {
	return b.T(string(key), args...)
}

// lookup 只查询单一语言包, 不执行回退
func (b *Bundle) lookup(lang, key string) string {
	return b.messages[lang][key]
}

// baseLanguage 提取 zh-CN 的主子标签 zh; 没有子标签时原样返回
func baseLanguage(lang string) string {
	if i := strings.IndexAny(lang, "-_"); i >= 0 {
		return lang[:i]
	}
	return lang
}
