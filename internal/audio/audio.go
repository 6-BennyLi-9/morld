package audio

import (
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"sync"

	ebiaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/jfreymuth/oggvorbis"
)

// SampleRate 是引擎唯一音频上下文的采样率
// 采样率不同的音频片段在加载前必须重新编码或重采样
const SampleRate = 44100

var (
	ctxOnce sync.Once
	ctx     *ebiaudio.Context
)

// context 惰性创建每个进程所允许的唯一音频上下文
func context() *ebiaudio.Context {
	ctxOnce.Do(func() {
		ctx = ebiaudio.NewContext(SampleRate)
	})
	return ctx
}

// Sound 是解码后的音频片段, 以原始立体声 float32 采样形式存储
type Sound struct {
	data []byte
}

// Load 从磁盘解码 OGG/Vorbis 文件
func Load(path string) (*Sound, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open audio %q: %w", path, err)
	}
	defer f.Close()

	return LoadReader(f, path)
}

// LoadFS 从 fsys 中解码指定路径的 OGG/Vorbis 文件
func LoadFS(fsys fs.FS, path string) (*Sound, error) {
	if fsys == nil {
		return nil, fmt.Errorf("audio: nil file system")
	}
	f, err := fsys.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open audio %q: %w", path, err)
	}
	defer f.Close()

	return LoadReader(f, path)
}

// LoadReader 从任意读取源解码 OGG/Vorbis 文件, name 仅用于错误信息
func LoadReader(r io.Reader, name string) (*Sound, error) {
	samples, format, err := oggvorbis.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("decode ogg %q: %w", name, err)
	}
	if format.SampleRate != SampleRate {
		return nil, fmt.Errorf("audio %q: sample rate %d, want %d", name, format.SampleRate, SampleRate)
	}
	if format.Channels != 2 {
		return nil, fmt.Errorf("audio %q: %d channels, want stereo", name, format.Channels)
	}

	data := make([]byte, len(samples)*4)
	for i, sample := range samples {
		binary.LittleEndian.PutUint32(data[i*4:], math.Float32bits(sample))
	}

	return &Sound{data: data}, nil
}

// Play 从头播放该音频片段. 重复调用会叠加多个声音,
// 这对短音效很有用. 空片段直接 panic, 不让空状态进入播放流程
func (s *Sound) Play() {
	if s == nil {
		panic("audio: nil Sound")
	}
	player := context().NewPlayerF32FromBytes(s.data)
	player.Play()
}

type Sounds map[string]*Sound

// Play 播放指定名称的音效, 未加载的名称直接 panic
func (s Sounds) Play(t string) {
	sound, ok := s[t]
	if !ok || sound == nil {
		panic(fmt.Sprintf("audio: sound %q is not loaded", t))
	}
	sound.Play()
}

func (s Sounds) Load(path string, name string) error {
	if s == nil {
		return fmt.Errorf("audio: nil Sounds map")
	}
	res, err := Load(path)
	if err != nil {
		return err
	}
	s[name] = res
	return nil
}

// LoadFS 从 fsys 中加载音频并注册到指定名称
func (s Sounds) LoadFS(fsys fs.FS, path string, name string) error {
	if s == nil {
		return fmt.Errorf("audio: nil Sounds map")
	}
	if fsys == nil {
		return fmt.Errorf("audio: nil file system")
	}
	res, err := LoadFS(fsys, path)
	if err != nil {
		return err
	}
	s[name] = res
	return nil
}
