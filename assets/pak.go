package assets

import (
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// pak 文件格式: 16 字节头 + 索引表 + 数据区
// 头: magic(8) + version(4) + entryCount(4), 全部为小端序
// 索引项: nameLen(4) + name(nameLen) + offset(8) + size(8), offset 从文件起始处计算
const (
	pakMagic   = "MORLDRES"
	pakVersion = uint32(1)
	pakHeader  = 16
	maxNameLen = 4096
)

type pakEntry struct {
	Offset int64
	Size   int64
}

// Archive 是从外部资源包读取的只读文件系统, 实现 fs.FS 接口
type Archive struct {
	file    *os.File
	entries map[string]pakEntry
	dirs    map[string][]fs.DirEntry
	path    string
	size    int64
}

// Open 打开外部资源包并解析索引, 调用方负责 Close
func Open(p string) (*Archive, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, fmt.Errorf("open asset archive %q: %w", p, err)
	}
	a, err := parseArchive(f, p)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return a, nil
}

// parseArchive 校验文件头并逐项读取索引
func parseArchive(f *os.File, p string) (*Archive, error) {
	stat, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat asset archive %q: %w", p, err)
	}

	var head [pakHeader]byte
	if _, err := io.ReadFull(f, head[:]); err != nil {
		return nil, fmt.Errorf("read asset archive header %q: %w", p, err)
	}
	if string(head[:8]) != pakMagic {
		return nil, fmt.Errorf("asset archive %q: invalid magic", p)
	}
	version := binary.LittleEndian.Uint32(head[8:12])
	if version != pakVersion {
		return nil, fmt.Errorf("asset archive %q: version %d, want %d", p, version, pakVersion)
	}
	count := binary.LittleEndian.Uint32(head[12:16])

	a := &Archive{
		file:    f,
		path:    p,
		size:    stat.Size(),
		entries: make(map[string]pakEntry, count),
		dirs:    make(map[string][]fs.DirEntry),
	}
	for i := uint32(0); i < count; i++ {
		name, err := readPakName(f)
		if err != nil {
			return nil, fmt.Errorf("asset archive %q entry %d: %w", p, i, err)
		}
		offset, err := readPakUint64(f)
		if err != nil {
			return nil, fmt.Errorf("asset archive %q entry %d: read offset: %w", p, i, err)
		}
		size, err := readPakUint64(f)
		if err != nil {
			return nil, fmt.Errorf("asset archive %q entry %d: read size: %w", p, i, err)
		}
		if offset < pakHeader || size < 0 || offset > uint64(a.size) || size > uint64(a.size)-offset {
			return nil, fmt.Errorf("asset archive %q entry %q: out of range", p, name)
		}
		if _, exists := a.entries[name]; exists {
			return nil, fmt.Errorf("asset archive %q: duplicate entry %q", p, name)
		}
		a.entries[name] = pakEntry{Offset: int64(offset), Size: int64(size)}
		a.addChild(path.Dir(name), path.Base(name), false, int64(size))
	}

	for dir, entries := range a.dirs {
		sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
		a.dirs[dir] = entries
	}
	return a, nil
}

// readPakName 读取一项资源的路径, 路径使用斜杠分隔
func readPakName(r io.Reader) (string, error) {
	var buf [4]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return "", fmt.Errorf("read name length: %w", err)
	}
	n := binary.LittleEndian.Uint32(buf[:])
	if n == 0 || n > maxNameLen {
		return "", fmt.Errorf("invalid name length %d", n)
	}
	data := make([]byte, n)
	if _, err := io.ReadFull(r, data); err != nil {
		return "", fmt.Errorf("read name: %w", err)
	}
	name := string(data)
	if !fs.ValidPath(name) {
		return "", fmt.Errorf("invalid entry path %q", name)
	}
	return name, nil
}

// readPakUint64 读取小端序 uint64
func readPakUint64(r io.Reader) (uint64, error) {
	var buf [8]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint64(buf[:]), nil
}

// addChild 把条目登记到所属目录, 并补齐所有祖先目录
func (a *Archive) addChild(dir, base string, isDir bool, size int64) {
	if dir == "" {
		dir = "."
	}
	a.ensureDir(dir)
	mode := fs.FileMode(0o444)
	infoSize := size
	if isDir {
		mode = fs.ModeDir | 0o555
		infoSize = 0
	}
	a.dirs[dir] = append(a.dirs[dir], pakDirEntry{
		name:  base,
		isDir: isDir,
		size:  infoSize,
		mode:  mode,
	})
}

// ensureDir 确保目录在父目录中有对应条目
func (a *Archive) ensureDir(dir string) {
	if dir == "" || dir == "." {
		return
	}
	if _, ok := a.dirs[dir]; ok {
		return
	}
	a.ensureDir(path.Dir(dir))
	a.dirs[dir] = nil
	a.addChild(path.Dir(dir), path.Base(dir), true, 0)
}

// Open 返回指定路径的只读文件或目录
func (a *Archive) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	if name == "." {
		return &pakDir{name: name, entries: a.dirs[name]}, nil
	}
	if e, ok := a.entries[name]; ok {
		return &pakFile{
			SectionReader: io.NewSectionReader(a.file, e.Offset, e.Size),
			info:          pakInfo{name: path.Base(name), size: e.Size, mode: 0o444},
		}, nil
	}
	if entries, ok := a.dirs[name]; ok {
		return &pakDir{name: name, entries: entries}, nil
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// Close 关闭底层资源包文件
func (a *Archive) Close() error {
	if a == nil || a.file == nil {
		return nil
	}
	return a.file.Close()
}

// Path 返回资源包文件路径
func (a *Archive) Path() string {
	return a.path
}

// pakFile 是资源包中的只读文件, 偏移量由独立的 SectionReader 维护
type pakFile struct {
	*io.SectionReader
	info pakInfo
}

func (f *pakFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (f *pakFile) Close() error               { return nil }

// pakDir 是资源包中的虚拟目录
type pakDir struct {
	name    string
	entries []fs.DirEntry
	offset  int
}

func (d *pakDir) Stat() (fs.FileInfo, error) {
	return pakInfo{name: path.Base(d.name), size: 0, mode: fs.ModeDir | 0o555}, nil
}

func (d *pakDir) Read([]byte) (int, error) {
	return 0, &fs.PathError{Op: "read", Path: d.name, Err: fs.ErrInvalid}
}

func (d *pakDir) Close() error { return nil }

// ReadDir 分批返回目录项, n 小于等于 0 时返回全部剩余项
func (d *pakDir) ReadDir(n int) ([]fs.DirEntry, error) {
	if d.offset >= len(d.entries) {
		if n <= 0 {
			return nil, nil
		}
		return nil, io.EOF
	}
	end := len(d.entries)
	if n > 0 && d.offset+n < end {
		end = d.offset + n
	}
	out := d.entries[d.offset:end]
	d.offset = end
	return out, nil
}

// pakDirEntry 实现 fs.DirEntry
type pakDirEntry struct {
	name  string
	isDir bool
	size  int64
	mode  fs.FileMode
}

func (e pakDirEntry) Name() string      { return e.name }
func (e pakDirEntry) IsDir() bool       { return e.isDir }
func (e pakDirEntry) Type() fs.FileMode { return e.mode.Type() }
func (e pakDirEntry) Info() (fs.FileInfo, error) {
	return pakInfo{name: e.name, size: e.size, mode: e.mode}, nil
}

// pakInfo 实现 fs.FileInfo
type pakInfo struct {
	name string
	size int64
	mode fs.FileMode
}

func (i pakInfo) Name() string       { return i.name }
func (i pakInfo) Size() int64        { return i.size }
func (i pakInfo) Mode() fs.FileMode  { return i.mode }
func (i pakInfo) ModTime() time.Time { return time.Time{} }
func (i pakInfo) IsDir() bool        { return i.mode.IsDir() }
func (i pakInfo) Sys() any           { return nil }

// pakSource 记录待打包文件的相对路径和磁盘路径
type pakSource struct {
	Name string
	Path string
	Size int64
}

// Pack 把 srcDir 下的资源写入 dstPath, 跳过源码和脚本文件
func Pack(srcDir, dstPath string) error {
	absSrc, err := filepath.Abs(srcDir)
	if err != nil {
		return fmt.Errorf("resolve source directory %q: %w", srcDir, err)
	}

	var sources []pakSource
	err = filepath.WalkDir(absSrc, func(p string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(absSrc, p)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		if !includePakSource(name) {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("stat source %q: %w", name, err)
		}
		sources = append(sources, pakSource{Name: name, Path: p, Size: info.Size()})
		return nil
	})
	if err != nil {
		return fmt.Errorf("walk source directory %q: %w", srcDir, err)
	}
	if len(sources) == 0 {
		return fmt.Errorf("no resources found in %q", srcDir)
	}
	sort.Slice(sources, func(i, j int) bool { return sources[i].Name < sources[j].Name })
	if uint64(len(sources)) > uint64(^uint32(0)) {
		return fmt.Errorf("too many resources: %d", len(sources))
	}

	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return fmt.Errorf("create output directory for %q: %w", dstPath, err)
	}
	out, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("create asset archive %q: %w", dstPath, err)
	}
	defer out.Close()

	header := make([]byte, pakHeader)
	copy(header[:8], pakMagic)
	binary.LittleEndian.PutUint32(header[8:12], pakVersion)
	binary.LittleEndian.PutUint32(header[12:16], uint32(len(sources)))
	if _, err := out.Write(header); err != nil {
		return fmt.Errorf("write asset archive header: %w", err)
	}

	dataOffset := int64(pakHeader)
	for _, src := range sources {
		if len(src.Name) > maxNameLen {
			return fmt.Errorf("resource name too long: %q", src.Name)
		}
		dataOffset += 4 + int64(len(src.Name)) + 16
	}

	offset := dataOffset
	for _, src := range sources {
		record := make([]byte, 0, 4+len(src.Name)+16)
		record = binary.LittleEndian.AppendUint32(record, uint32(len(src.Name)))
		record = append(record, src.Name...)
		record = binary.LittleEndian.AppendUint64(record, uint64(offset))
		record = binary.LittleEndian.AppendUint64(record, uint64(src.Size))
		if _, err := out.Write(record); err != nil {
			return fmt.Errorf("write asset archive index %q: %w", src.Name, err)
		}
		offset += src.Size
	}

	for _, src := range sources {
		in, err := os.Open(src.Path)
		if err != nil {
			return fmt.Errorf("open resource %q: %w", src.Name, err)
		}
		n, copyErr := io.Copy(out, in)
		closeErr := in.Close()
		if copyErr != nil {
			return fmt.Errorf("write resource %q: %w", src.Name, copyErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close resource %q: %w", src.Name, closeErr)
		}
		if n != src.Size {
			return fmt.Errorf("resource %q: wrote %d bytes, want %d", src.Name, n, src.Size)
		}
	}
	if err := out.Sync(); err != nil {
		return fmt.Errorf("sync asset archive %q: %w", dstPath, err)
	}
	return nil
}

// includePakSource 过滤不进入资源包的文件
func includePakSource(name string) bool {
	base := path.Base(name)
	if strings.HasPrefix(base, ".") {
		return false
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".go", ".py":
		return false
	}
	return true
}
