package scripts

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/6-BennyLi-9/morld/assets"
	"github.com/6-BennyLi-9/morld/src/contentutil/i18n"
	"github.com/6-BennyLi-9/morld/src/contentutil/morldaudio"
)

// 验证外部资源包可从 fs.FS 中独立读取
func TestExternalAssets(t *testing.T) {
	packPath := filepath.Join(t.TempDir(), assets.DefaultName)
	if err := assets.Pack(filepath.Join("..", "..", "assets"), packPath); err != nil {
		t.Fatalf("pack assets: %v", err)
	}

	archive, err := assets.Open(packPath)
	if err != nil {
		t.Fatalf("open asset archive: %v", err)
	}
	defer archive.Close()

	if _, err := morldaudio.LoadFS(archive, "audio/ohno.ogg"); err != nil {
		t.Fatalf("load archived audio: %v", err)
	}

	bundle, err := i18n.LoadFS(archive, "locale", "zh-CN")
	if err != nil {
		t.Fatalf("load archived locale: %v", err)
	}
	if got := bundle.Languages(); len(got) < 2 {
		t.Errorf("archived locale count = %d, want >= 2", len(got))
	}
	if got := bundle.T("screen.test_title"); got == "screen.test_title" {
		t.Error("archived locale missing screen.test_title")
	}
}

// 验证目录遍历可用, 且源码与脚本不会进入资源包
func TestArchiveEntries(t *testing.T) {
	packPath := filepath.Join(t.TempDir(), assets.DefaultName)
	if err := assets.Pack(filepath.Join("..", "..", "assets"), packPath); err != nil {
		t.Fatalf("pack assets: %v", err)
	}
	archive, err := assets.Open(packPath)
	if err != nil {
		t.Fatalf("open asset archive: %v", err)
	}
	defer archive.Close()

	entries, err := fs.ReadDir(archive, "locale")
	if err != nil {
		t.Fatalf("read locale directory: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("locale directory is empty")
	}
	for _, entry := range entries {
		if entry.IsDir() {
			t.Errorf("unexpected directory in locale: %s", entry.Name())
		}
	}

	for _, name := range []string{"assets.go", "locale/sort.py"} {
		if _, err := fs.Stat(archive, name); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("entry %q should not be packed, got error %v", name, err)
		}
	}
}
