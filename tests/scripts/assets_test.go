package scripts

import (
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/6-BennyLi-9/morld/assets"
	"github.com/6-BennyLi-9/morld/src/contentutil/i18n"
	"github.com/6-BennyLi-9/morld/src/contentutil/morldaudio"
	"github.com/6-BennyLi-9/morld/tests"
)

// 验证外部资源包可从 fs.FS 中独立读取
func TestExternalAssets(t *testing.T) {
	packPath := filepath.Join(t.TempDir(), assets.DefaultName)
	tests.AssertNoErr(t, assets.Pack(filepath.Join("..", "..", "assets"), packPath), "pack assets")

	archive, err := assets.Open(packPath)
	tests.AssertNoErr(t, err, "open asset archive")
	defer archive.Close()

	_, err = morldaudio.LoadFS(archive, "audio/ohno.ogg")
	tests.AssertNoErr(t, err, "load archived audio")

	bundle, err := i18n.LoadFS(archive, "locale", "zh-CN")
	tests.AssertNoErr(t, err, "load archived locale")
	tests.AssertTrue(t, len(bundle.Languages()) >= 2, "archived locale count = %d, want >= 2", len(bundle.Languages()))
	tests.AssertFalse(t, bundle.T("screen.test_title") == "screen.test_title", "archived locale should translate screen.test_title")
}

// 验证目录遍历可用, 且源码与脚本不会进入资源包
func TestArchiveEntries(t *testing.T) {
	packPath := filepath.Join(t.TempDir(), assets.DefaultName)
	tests.AssertNoErr(t, assets.Pack(filepath.Join("..", "..", "assets"), packPath), "pack assets")
	archive, err := assets.Open(packPath)
	tests.AssertNoErr(t, err, "open asset archive")
	defer archive.Close()

	entries, err := fs.ReadDir(archive, "locale")
	tests.AssertNoErr(t, err, "read locale directory")
	tests.AssertFalse(t, len(entries) == 0, "locale directory is empty")
	for _, entry := range entries {
		tests.AssertFalse(t, entry.IsDir(), "unexpected directory in locale: %s", entry.Name())
	}

	for _, name := range []string{"assets.go", "locale/sort.py"} {
		_, err := fs.Stat(archive, name)
		tests.AssertErrorIs(t, err, fs.ErrNotExist, "entry %q should not be packed", name)
	}
}
