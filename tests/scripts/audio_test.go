package scripts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/6-BennyLi-9/morld/src/contentutil/morldaudio"
	"github.com/6-BennyLi-9/morld/tests"
)

// 返回项目自带的 ogg 音频磁盘路径
func sampleAudioPath(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "assets", "audio", "ohno.ogg")
}

// 验证从磁盘加载有效音频
func TestAudioLoadFromDisk(t *testing.T) {
	sound, err := morldaudio.Load(sampleAudioPath(t))
	tests.AssertNoErr(t, err, "Load()")
	tests.AssertNotNil(t, sound, "Load() should return a sound")
}

// 验证从文件系统加载有效音频
func TestAudioLoadFS(t *testing.T) {
	fsys := os.DirFS(filepath.Join("..", "..", "assets"))
	sound, err := morldaudio.LoadFS(fsys, "audio/ohno.ogg")
	tests.AssertNoErr(t, err, "LoadFS()")
	tests.AssertNotNil(t, sound, "LoadFS() should return a sound")
}

// 验证无效数据解码失败
func TestAudioLoadReaderInvalid(t *testing.T) {
	_, err := morldaudio.LoadReader(strings.NewReader("not an ogg stream"), "bad.ogg")
	tests.AssertErr(t, err, "LoadReader() with invalid data should fail")
}

// 验证加载不存在的文件返回错误
func TestAudioLoadMissing(t *testing.T) {
	_, err := morldaudio.Load(filepath.Join(t.TempDir(), "missing.ogg"))
	tests.AssertErr(t, err, "Load() of missing file should fail")
	fsys := os.DirFS(t.TempDir())
	_, err = morldaudio.LoadFS(fsys, "missing.ogg")
	tests.AssertErr(t, err, "LoadFS() of missing file should fail")
}

// 验证 Sounds 从磁盘与文件系统注册音频, 并在失败时不写入
func TestSoundsLoad(t *testing.T) {
	sounds := make(morldaudio.Sounds)
	path := sampleAudioPath(t)
	tests.AssertNoErr(t, sounds.Load(path, "ohno"), "Sounds.Load()")
	tests.AssertNotNil(t, sounds["ohno"], "Sounds.Load() should register the sound")

	fsys := os.DirFS(filepath.Join("..", "..", "assets"))
	tests.AssertNoErr(t, sounds.LoadFS(fsys, "audio/ohno.ogg", "ohno_fs"), "Sounds.LoadFS()")
	tests.AssertNotNil(t, sounds["ohno_fs"], "Sounds.LoadFS() should register the sound")

	tests.AssertErr(t, sounds.Load(filepath.Join(t.TempDir(), "missing.ogg"), "missing"), "Sounds.Load() of missing file should fail")
	tests.AssertNil(t, sounds["missing"], "Sounds.Load() should not register a sound on failure")
}
