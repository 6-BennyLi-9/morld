package scripts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/6-BennyLi-9/morld/src/contentutil/morldaudio"
)

// 返回项目自带的 ogg 音频磁盘路径
func sampleAudioPath(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "assets", "audio", "ohno.ogg")
}

// 验证从磁盘加载有效音频
func TestAudioLoadFromDisk(t *testing.T) {
	sound, err := morldaudio.Load(sampleAudioPath(t))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if sound == nil {
		t.Fatal("Load() returned nil sound")
	}
}

// 验证从文件系统加载有效音频
func TestAudioLoadFS(t *testing.T) {
	fsys := os.DirFS(filepath.Join("..", "..", "assets"))
	sound, err := morldaudio.LoadFS(fsys, "audio/ohno.ogg")
	if err != nil {
		t.Fatalf("LoadFS() error = %v", err)
	}
	if sound == nil {
		t.Fatal("LoadFS() returned nil sound")
	}
}

// 验证无效数据解码失败
func TestAudioLoadReaderInvalid(t *testing.T) {
	if _, err := morldaudio.LoadReader(strings.NewReader("not an ogg stream"), "bad.ogg"); err == nil {
		t.Error("LoadReader() with invalid data should return an error")
	}
}

// 验证加载不存在的文件返回错误
func TestAudioLoadMissing(t *testing.T) {
	if _, err := morldaudio.Load(filepath.Join(t.TempDir(), "missing.ogg")); err == nil {
		t.Error("Load() of missing file should return an error")
	}
	fsys := os.DirFS(t.TempDir())
	if _, err := morldaudio.LoadFS(fsys, "missing.ogg"); err == nil {
		t.Error("LoadFS() of missing file should return an error")
	}
}

// 验证 Sounds 从磁盘与文件系统注册音频, 并在失败时不写入
func TestSoundsLoad(t *testing.T) {
	sounds := make(morldaudio.Sounds)
	path := sampleAudioPath(t)
	if err := sounds.Load(path, "ohno"); err != nil {
		t.Fatalf("Sounds.Load() error = %v", err)
	}
	if sounds["ohno"] == nil {
		t.Error("Sounds.Load() did not register the sound")
	}

	fsys := os.DirFS(filepath.Join("..", "..", "assets"))
	if err := sounds.LoadFS(fsys, "audio/ohno.ogg", "ohno_fs"); err != nil {
		t.Fatalf("Sounds.LoadFS() error = %v", err)
	}
	if sounds["ohno_fs"] == nil {
		t.Error("Sounds.LoadFS() did not register the sound")
	}

	if err := sounds.Load(filepath.Join(t.TempDir(), "missing.ogg"), "missing"); err == nil {
		t.Error("Sounds.Load() of missing file should return an error")
	}
	if sounds["missing"] != nil {
		t.Error("Sounds.Load() registered a sound on failure")
	}
}
