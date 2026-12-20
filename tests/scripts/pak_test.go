package scripts

import (
	"bytes"
	"encoding/binary"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/6-BennyLi-9/morld/assets"
	"github.com/6-BennyLi-9/morld/tests"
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
	tests.AssertNoErr(t, os.WriteFile(p, buf.Bytes(), 0644), "write test pak")
	return p
}

// 验证文件头截断, magic 与版本非法时打开失败
func TestPakHeaderErrors(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.pak")
	tests.AssertNoErr(t, os.WriteFile(empty, nil, 0644), "write empty pak")
	short := filepath.Join(dir, "short.pak")
	tests.AssertNoErr(t, os.WriteFile(short, []byte("MOR"), 0644), "write short pak")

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
			_, err := assets.Open(c.path)
			tests.AssertErr(t, err, "Open() of invalid header should fail")
		})
	}

	_, err := assets.Open(filepath.Join(dir, "missing.pak"))
	tests.AssertErr(t, err, "Open() of missing file should fail")
}

// 验证索引项非法时打开失败
func TestPakEntryErrors(t *testing.T) {
	zeroNameLen := uint32(0)
	tooLongNameLen := uint32(4097)
	two := uint32(2)

	t.Run("zero name length", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "a", nameLen: &zeroNameLen, offset: 16, size: 0}}, nil)
		_, err := assets.Open(p)
		tests.AssertErr(t, err, "Open() should reject zero name length")
	})

	t.Run("too long name length", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "a", nameLen: &tooLongNameLen, offset: 16, size: 0}}, nil)
		_, err := assets.Open(p)
		tests.AssertErr(t, err, "Open() should reject oversized name length")
	})

	t.Run("invalid path", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "../bad", offset: 16, size: 0}}, nil)
		_, err := assets.Open(p)
		tests.AssertErr(t, err, "Open() should reject invalid entry path")
	})

	t.Run("offset before header", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "a.txt", offset: 15, size: 0}}, nil)
		_, err := assets.Open(p)
		tests.AssertErr(t, err, "Open() should reject offset before data area")
	})

	t.Run("offset beyond file", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "a.txt", offset: 1000, size: 0}}, nil)
		_, err := assets.Open(p)
		tests.AssertErr(t, err, "Open() should reject offset beyond file size")
	})

	t.Run("size beyond file", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{{name: "a.txt", offset: 16, size: 1000}}, nil)
		_, err := assets.Open(p)
		tests.AssertErr(t, err, "Open() should reject size beyond file size")
	})

	t.Run("duplicate entry", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, nil, []pakEntrySpec{
			{name: "a.txt", offset: 16, size: 0},
			{name: "a.txt", offset: 16, size: 0},
		}, nil)
		_, err := assets.Open(p)
		tests.AssertErr(t, err, "Open() should reject duplicate entry")
	})

	t.Run("truncated index", func(t *testing.T) {
		p := makePak(t, "MORLDRES", 1, &two, []pakEntrySpec{{name: "a.txt", offset: 16, size: 0}}, nil)
		_, err := assets.Open(p)
		tests.AssertErr(t, err, "Open() should reject truncated index")
	})
}

// 打包项目资源并返回 Archive, 由调用方负责关闭
func openPackedAssets(t *testing.T) *assets.Archive {
	t.Helper()
	packPath := filepath.Join(t.TempDir(), assets.DefaultName)
	tests.AssertNoErr(t, assets.Pack(filepath.Join("..", "..", "assets"), packPath), "pack assets")
	archive, err := assets.Open(packPath)
	tests.AssertNoErr(t, err, "open archive")
	tests.AssertEq(t, archive.Path(), packPath, "Archive.Path()")
	return archive
}

// 验证 Archive 实现 fs.FS 的各接口行为
func TestArchiveFSOperations(t *testing.T) {
	archive := openPackedAssets(t)
	defer archive.Close()

	root, err := archive.Open(".")
	tests.AssertNoErr(t, err, "Open(.)")
	defer root.Close()
	info, err := root.Stat()
	tests.AssertNoErr(t, err, "root Stat()")
	tests.AssertTrue(t, info.IsDir(), "root Stat().IsDir()")
	_, err = root.Read(make([]byte, 1))
	tests.AssertErrorIs(t, err, fs.ErrInvalid, "root Read()")

	file, err := archive.Open("locale/zh-CN.json")
	tests.AssertNoErr(t, err, "Open(locale/zh-CN.json)")
	defer file.Close()
	finfo, err := file.Stat()
	tests.AssertNoErr(t, err, "file Stat()")
	tests.AssertFalse(t, finfo.IsDir(), "file info IsDir()")
	tests.AssertEq(t, finfo.Name(), "zh-CN.json", "file info name")
	tests.AssertTrue(t, finfo.Size() > 0, "file info size = %d, want positive", finfo.Size())
	tests.AssertEq(t, finfo.Mode(), fs.FileMode(0444), "file info mode")
	tests.AssertTrue(t, finfo.ModTime().IsZero() && finfo.Sys() == nil, "file info ModTime/Sys should be zero/nil")
	data, err := io.ReadAll(file)
	tests.AssertNoErr(t, err, "read packed file")
	tests.AssertFalse(t, len(data) == 0, "packed file is empty")

	for _, bad := range []string{"../bad", "", "/abs", "a//b"} {
		_, err := archive.Open(bad)
		tests.AssertErrorIs(t, err, fs.ErrInvalid, "Open(%q)", bad)
	}
	_, err = archive.Open("nonexistent")
	tests.AssertErrorIs(t, err, fs.ErrNotExist, "Open(nonexistent)")
}

// 验证 pakDir.ReadDir 支持分批读取, 耗尽后返回 io.EOF
func TestArchiveReadDir(t *testing.T) {
	archive := openPackedAssets(t)
	defer archive.Close()

	root, err := archive.Open(".")
	tests.AssertNoErr(t, err, "Open(.)")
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
		tests.AssertNoErr(t, err, "ReadDir(1)")
		all = append(all, batch...)
	}
	tests.AssertTrue(t, len(all) >= 2, "root entry count = %d, want >= 2", len(all))

	dir, err := archive.Open("locale")
	tests.AssertNoErr(t, err, "Open(locale)")
	defer dir.Close()
	localeDir := dir.(fs.ReadDirFile)
	rest, err := localeDir.ReadDir(-1)
	tests.AssertNoErr(t, err, "ReadDir(-1)")
	tests.AssertFalse(t, len(rest) == 0, "locale directory has no entries")
	_, err = localeDir.ReadDir(1)
	tests.AssertErrorIs(t, err, io.EOF, "ReadDir(1) after exhaustion")
	batch, err := localeDir.ReadDir(0)
	tests.AssertNoErr(t, err, "ReadDir(0) after exhaustion")
	tests.AssertNil(t, batch, "ReadDir(0) after exhaustion")

	first, err := rest[0].Info()
	tests.AssertNoErr(t, err, "entry Info()")
	tests.AssertEq(t, first.Name(), rest[0].Name(), "entry Info().Name()")
	tests.AssertEq(t, first.ModTime(), time.Time{}, "entry Info().ModTime()")
}

// 验证打包空目录时返回错误
func TestPackEmptyDirectory(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "empty.pak")
	tests.AssertErr(t, assets.Pack(t.TempDir(), dst), "Pack() of empty directory should fail")
}

// 验证环境变量可覆盖资源包默认路径
func TestDefaultPathFromEnv(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "custom.pak")
	t.Setenv(assets.EnvPath, custom)
	tests.AssertEq(t, assets.DefaultPath(), custom, "DefaultPath()")
}
