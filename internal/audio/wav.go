package audio

import (
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
)

// LoadWAV 从磁盘解码 16 位立体声 PCM WAV 文件
func LoadWAV(path string) (*Sound, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open wav %q: %w", path, err)
	}
	defer f.Close()

	return LoadWAVReader(f, path)
}

// LoadWAVFS 从 fsys 中解码 16 位立体声 PCM WAV 文件
func LoadWAVFS(fsys fs.FS, path string) (*Sound, error) {
	if fsys == nil {
		return nil, fmt.Errorf("audio: nil file system")
	}
	f, err := fsys.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open wav %q: %w", path, err)
	}
	defer f.Close()

	return LoadWAVReader(f, path)
}

// LoadWAVReader 从任意读取源解码 WAV 文件, name 仅用于错误信息
func LoadWAVReader(r io.Reader, name string) (*Sound, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read wav %q: %w", name, err)
	}
	return decodeWAV(data, name)
}

// decodeWAV 解析 RIFF 块, 要求 PCM 16 位立体声且采样率与引擎一致
func decodeWAV(data []byte, name string) (*Sound, error) {
	if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return nil, fmt.Errorf("wav %q: invalid RIFF header", name)
	}

	var format, pcm []byte
	for pos := 12; pos+8 <= len(data); {
		id := string(data[pos : pos+4])
		size := binary.LittleEndian.Uint32(data[pos+4 : pos+8])
		pos += 8
		if uint64(pos)+uint64(size) > uint64(len(data)) {
			return nil, fmt.Errorf("wav %q: chunk %q out of range", name, id)
		}
		chunk := data[pos : pos+int(size)]
		switch id {
		case "fmt ":
			format = chunk
		case "data":
			pcm = chunk
		}
		pos += int(size) + int(size%2)
	}

	if len(format) < 16 {
		return nil, fmt.Errorf("wav %q: missing fmt chunk", name)
	}
	if audioFormat := binary.LittleEndian.Uint16(format[0:2]); audioFormat != 1 {
		return nil, fmt.Errorf("wav %q: unsupported audio format %d", name, audioFormat)
	}
	if channels := binary.LittleEndian.Uint16(format[2:4]); channels != 2 {
		return nil, fmt.Errorf("wav %q: %d channels, want stereo", name, channels)
	}
	if rate := binary.LittleEndian.Uint32(format[4:8]); rate != SampleRate {
		return nil, fmt.Errorf("wav %q: sample rate %d, want %d", name, rate, SampleRate)
	}
	if bits := binary.LittleEndian.Uint16(format[14:16]); bits != 16 {
		return nil, fmt.Errorf("wav %q: %d bits per sample, want 16", name, bits)
	}
	if len(pcm) == 0 || len(pcm)%4 != 0 {
		return nil, fmt.Errorf("wav %q: invalid PCM data size %d", name, len(pcm))
	}

	samples := len(pcm) / 4
	out := make([]byte, samples*4)
	for i := 0; i < samples; i++ {
		sample := int16(binary.LittleEndian.Uint16(pcm[i*4:]))
		binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(float32(float64(sample)/32768)))
	}
	return &Sound{data: out}, nil
}

// LoadWAVFS 从 fsys 中加载 WAV 并注册到指定名称
func (s Sounds) LoadWAVFS(fsys fs.FS, path, name string) error {
	if s == nil {
		return fmt.Errorf("audio: nil Sounds map")
	}
	res, err := LoadWAVFS(fsys, path)
	if err != nil {
		return err
	}
	s[name] = res
	return nil
}
