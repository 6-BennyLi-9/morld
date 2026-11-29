package audio

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"sync"

	ebiaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/jfreymuth/oggvorbis"
)

// SampleRate 是引擎唯一音频上下文的采样率。
// 采样率不同的音频片段在加载前必须重新编码或重采样。
const SampleRate = 44100

var (
	ctxOnce sync.Once
	ctx     *ebiaudio.Context
)

// context 惰性创建每个进程所允许的唯一音频上下文。
func context() *ebiaudio.Context {
	ctxOnce.Do(func() {
		ctx = ebiaudio.NewContext(SampleRate)
	})
	return ctx
}

// Sound 是解码后的音频片段，以原始立体声 float32 采样形式存储。
type Sound struct {
	data []byte
}

// Load 从磁盘解码 OGG/Vorbis 文件。
func Load(path string) (*Sound, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open audio %q: %w", path, err)
	}
	defer f.Close()

	samples, format, err := oggvorbis.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("decode ogg %q: %w", path, err)
	}
	if format.SampleRate != SampleRate {
		return nil, fmt.Errorf("audio %q: sample rate %d, want %d", path, format.SampleRate, SampleRate)
	}
	if format.Channels != 2 {
		return nil, fmt.Errorf("audio %q: %d channels, want stereo", path, format.Channels)
	}

	data := make([]byte, len(samples)*4)
	for i, sample := range samples {
		binary.LittleEndian.PutUint32(data[i*4:], math.Float32bits(sample))
	}

	return &Sound{data: data}, nil
}

// Play 从头播放该音频片段。重复调用会叠加多个声音，
// 这对短音效很有用。
func (s *Sound) Play() {
	player := context().NewPlayerF32FromBytes(s.data)
	player.Play()
}

type Sounds map[string]*Sound

func (s Sounds) Play(t string) {
	s[t].Play()
}

func (s Sounds) Load(path string, name string) error {
	res, err := Load(path)
	if err != nil {
		return err
	} else {
		s[name] = res
		return nil
	}
}
