package test

import (
	"bytes"
	"encoding/binary"
	"os"
	"strings"
	"testing"

	"github.com/6-BennyLi-9/morld/internal/audio"
)

// sampleWAV 构造一段两帧的 16 位立体声 PCM WAV 数据
func sampleWAV() []byte {
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(4+8+16+8+8))
	buf.WriteString("WAVE")
	buf.WriteString("fmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(2))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(audio.SampleRate))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(audio.SampleRate*4))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(4))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(8))
	for _, sample := range []int16{0, 16384, -16384, 32767} {
		_ = binary.Write(&buf, binary.LittleEndian, sample)
	}
	return buf.Bytes()
}

// 验证 WAV 解码接受合法片段并拒绝非法输入
func TestLoadWAVReader(t *testing.T) {
	sound, err := audio.LoadWAVReader(bytes.NewReader(sampleWAV()), "sample.wav")
	if err != nil {
		t.Fatalf("LoadWAVReader() error = %v", err)
	}
	if sound == nil {
		t.Fatal("LoadWAVReader() returned nil sound")
	}
	if _, err := audio.LoadWAVReader(strings.NewReader("not a wav"), "bad.wav"); err == nil {
		t.Fatal("LoadWAVReader() accepted an invalid header")
	}
}

// 验证卡牌音效作为外部资源可以被加载
func TestLoadCardSounds(t *testing.T) {
	fsys := os.DirFS("..")
	for _, name := range []string{"draw", "play"} {
		sound, err := audio.LoadWAVFS(fsys, "assets/audio/"+name+".wav")
		if err != nil {
			t.Fatalf("LoadWAVFS(%s) error = %v", name, err)
		}
		if sound == nil {
			t.Fatalf("LoadWAVFS(%s) returned nil sound", name)
		}
	}
}
