package test

import (
	"testing"

	"github.com/6-BennyLi-9/morld/assets"
	"github.com/6-BennyLi-9/morld/internal/audio"
	"github.com/6-BennyLi-9/morld/internal/i18n"
)

// 验证嵌入资源可从 fs.FS 中独立读取
func TestEmbeddedAssets(t *testing.T) {
	if _, err := audio.LoadFS(assets.FS, "audio/ohno.ogg"); err != nil {
		t.Fatalf("load embedded audio: %v", err)
	}

	bundle, err := i18n.LoadFS(assets.FS, "locale", "zh-CN")
	if err != nil {
		t.Fatalf("load embedded locale: %v", err)
	}
	if got := bundle.Languages(); len(got) < 2 {
		t.Errorf("embedded locale count = %d, want >= 2", len(got))
	}
	if got := bundle.T("screen.test_title"); got == "screen.test_title" {
		t.Error("embedded locale missing screen.test_title")
	}
}
