package test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/6-BennyLi-9/morld/assets"
)

// 构造测试用 pak 索引项, nameLen 为 nil 时使用 name 的长度
type pakEntrySpec struct {
	name    string
	nameLen *uint32
	offset  uint64
	size    uint64
}

// 按给定字段写出一个测试用 pak 文件并返回路径
func makePak(t *testing.T, magic string, version uint32, count *uint32, entries []pakEntrySpec, payload []byte) string {
	t.Helper()
	var buf bytes.Buffer
	buf.WriteString(magic)
	_ = binary.Write(&buf, binary.LittleEndian, version)
	n := uint32(len(entries))
	if count != nil {
		n = *count
	}
	_ = binary.Write(&buf, binary.LittleEndian, n)
	for _, e := range entries {
		nl := uint32(len(e.name))
		if e.nameLen != nil {
			nl = *e.nameLen
		}
		_ = binary.Write(&buf, binary.LittleEndian, nl)
		buf.WriteString(e.name)
		_ = binary.Write(&buf, binary.LittleEndian, e.offset)
		_ = binary.Write(&buf, binary.LittleEndian, e.size)
	}
	buf.Write(payload)
	p := filepath.Join(t.TempDir(), "test.pak")
	if err := os.WriteFile(p, buf.Bytes(), 0644); err != nil {
		t.Fatalf("write test pak: %v", err)
	}
	return p
}

// 验证文件头截断, magic 与版本非法时打开失败
func TestPakHeaderErrors(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.pak")
	if err := os.WriteFile(empty, nil, 0644); err != nil {
		t.Fatalf("write empty pak: %v", err)
	}
	short := filepath.Join(dir, "short.pak")
	if err := os.WriteFile(short, []byte("MOR"), 0644); err != nil {
		t.Fatalf("write short pak: %v", err)
	}

	cases := []struct {
		name string
		path string
	}{
		{"empty", empty},
		{"short header", short},
		{"invalid magic", makePak(t, "BADMAGIC", 1, nil, nil, nil)},
		{"wrong version", makePak(t, "MORLDRES", 2, nil, nil, nil)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := assets.Open(c.path); err == nil {
				t.Error("Open() should return an error for invalid header")
			}
		})
	}

	if _, err := assets.Open(filepath.Join(dir, "missing.pak")); err == nil {
		t.Error("Open() of missing file should return an error")
	}
}

// 验证索引项非法时打开失败
func TestPakEntryErrors(t *testing.T) {
	zeroNameLen := uint32(0)
	tooLongNameLen := uint32(4097)
	two := uint32(2)

	t.Run("zero name length", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "a", nameLen: &zeroNameLen, offset: 16, size: 0}}, nil)
		if _, err := assets.Open(p); err == nil {
			t.Error("Open() should reject zero name length")
		}
	})

	t.Run("too long name length", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "a", nameLen: &tooLongNameLen, offset: 16, size: 0}}, nil)
		if _, err := assets.Open(p); err == nil {
			t.Error("Open() should reject oversized name length")
		}
	})

	t.Run("invalid path", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "../bad", offset: 16, size: 0}}, nil)
		if _, err := assets.Open(p); err == nil {
			t.Error("Open() should reject invalid entry path")
		}
	})

	t.Run("offset before header", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "a.txt", offset: 15, size: 0}}, nil)
		if _, err := assets.Open(p); err == nil {
			t.Error("Open() should reject offset before data area")
		}
	})

	t.Run("offset beyond file", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "a.txt", offset: 1000, size: 0}}, nil)
		if _, err := assets.Open(p); err == nil {
			t.Error("Open() should reject offset beyond file size")
		}
	})

	t.Run("size beyond file", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "a.txt", offset: 16, size: 1000}}, nil)
		if _, err := assets.Open(p); err == nil {
			t.Error("Open() should reject size beyond file size")
		}
	})

	t.Run("duplicate entry", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{
			{name: "a.txt", offset: 16, size: 0},
			{name: "a.txt", offset: 16, size: 0},
		}, nil)
		if _, err := assets.Open(p); err == nil {
			t.Error("Open() should reject duplicate entry")
		}
	})

	t.Run("truncated index", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, &two, []pakEntrySpec{{name: "a.txt", offset: 16, size: 0}}, nil)
		if _, err := assets.Open(p); err == nil {
			t.Error("Open() should reject truncated index")
		}
	})
}

// 打包项目资源并返回 Archive, 由调用方负责关闭
func openPackedAssets(t *testing.T) *assets.Archive {
	t.Helper()
	packPath := filepath.Join(t.TempDir(), assets.DefaultName)
	if err := assets.Pack(filepath.Join("..", "assets"), packPath); err != nil {
		t.Fatalf("pack assets: %v", err)
	}
	archive, err := assets.Open(packPath)
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	if got := archive.Path(); got != packPath {
		t.Errorf("Path() = %q, want %q", got, packPath)
	}
	return archive
}

// 验证 Archive 实现 fs.FS 的各接口行为
func TestArchiveFSOperations(t *testing.T) {
	archive := openPackedAssets(t)
	defer archive.Close()

	root, err := archive.Open(".")
	if err != nil {
		t.Fatalf("Open(.) error = %v", err)
	}
	defer root.Close()
	info, err := root.Stat()
	if err != nil {
		t.Fatalf("root Stat() error = %v", err)
	}
	if !info.IsDir() {
		t.Error("root Stat().IsDir() = false, want true")
	}
	if _, err := root.Read(make([]byte, 1)); !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("root Read() error = %v, want fs.ErrInvalid", err)
	}

	file, err := archive.Open("locale/zh-CN.json")
	if err != nil {
		t.Fatalf("Open(locale/zh-CN.json) error = %v", err)
	}
	defer file.Close()
	finfo, err := file.Stat()
	if err != nil {
		t.Fatalf("file Stat() error = %v", err)
	}
	if finfo.IsDir() || finfo.Name() != "zh-CN.json" {
		t.Errorf("file info = name %q isDir %t, want zh-CN.json non-dir", finfo.Name(), finfo.IsDir())
	}
	if finfo.Size() <= 0 || finfo.Mode() != 0444 {
		t.Errorf("file info = size %d mode %v, want positive size and 0444", finfo.Size(), finfo.Mode())
	}
	if !finfo.ModTime().IsZero() || finfo.Sys() != nil {
		t.Error("file info ModTime/Sys should be zero/nil")
	}
	data, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("read packed file: %v", err)
	}
	if len(data) == 0 {
		t.Error("packed file is empty")
	}

	for _, bad := range []string{"../bad", "", "/abs", "a//b"} {
		if _, err := archive.Open(bad); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("Open(%q) error = %v, want fs.ErrInvalid", bad, err)
		}
	}
	if _, err := archive.Open("nonexistent"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open(nonexistent) error = %v, want fs.ErrNotExist", err)
	}
}

// 验证 pakDir.ReadDir 支持分批读取, 耗尽后返回 io.EOF
func TestArchiveReadDir(t *testing.T) {
	archive := openPackedAssets(t)
	defer archive.Close()

	root, err := archive.Open(".")
	if err != nil {
		t.Fatalf("Open(.) error = %v", err)
	}
	defer root.Close()
	rdf, ok := root.(fs.ReadDirFile)
	if !ok {
		t.Fatal("root does not implement fs.ReadDirFile")
	}

	var all []fs.DirEntry
	for {
		batch, err := rdf.ReadDir(1)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("ReadDir(1) error = %v", err)
		}
		all = append(all, batch...)
	}
	if len(all) < 2 {
		t.Fatalf("root entry count = %d, want >= 2", len(all))
	}

	dir, err := archive.Open("locale")
	if err != nil {
		t.Fatalf("Open(locale) error = %v", err)
	}
	defer dir.Close()
	localeDir := dir.(fs.ReadDirFile)
	rest, err := localeDir.ReadDir(-1)
	if err != nil {
		t.Fatalf("ReadDir(-1) error = %v", err)
	}
	if len(rest) == 0 {
		t.Fatal("locale directory has no entries")
	}
	if _, err := localeDir.ReadDir(1); !errors.Is(err, io.EOF) {
		t.Errorf("ReadDir(1) after exhaustion error = %v, want io.EOF", err)
	}
	if batch, err := localeDir.ReadDir(0); err != nil || batch != nil {
		t.Errorf("ReadDir(0) after exhaustion = %v, %v, want nil, nil", batch, err)
	}

	first, err := rest[0].Info()
	if err != nil {
		t.Fatalf("entry Info() error = %v", err)
	}
	if first.Name() != rest[0].Name() || first.ModTime() != (time.Time{}) {
		t.Errorf("entry info = name %q, want %q and zero time", first.Name(), rest[0].Name())
	}
}

// 验证打包空目录时返回错误
func TestPackEmptyDirectory(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "empty.pak")
	if err := assets.Pack(t.TempDir(), dst); err == nil {
		t.Error("Pack() of empty directory should return an error")
	}
}

// 验证环境变量可覆盖资源包默认路径
func TestDefaultPathFromEnv(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "custom.pak")
	t.Setenv(assets.EnvPath, custom)
	if got := assets.DefaultPath(); got != custom {
		t.Errorf("DefaultPath() = %q, want %q", got, custom)
	}
}
