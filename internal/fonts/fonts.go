package fonts

import (
	"io"
	"log"
	"os"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/opentype"
)

// Load 按平台候选列表加载指定像素大小的系统字体
// 找不到可用字体时回退到内置字体, 保证永不返回 nil
func Load(size float64) text.Face {
	for _, path := range candidates() {
		if face := loadFile(path, size); face != nil {
			return face
		}
	}
	log.Printf("未找到可用的中文字体, 回退到内置字体")
	return text.NewGoXFace(basicfont.Face7x13)
}

// candidates 返回当前平台的系统字体候选路径
func candidates() []string {
	switch runtime.GOOS {
	case "windows":
		return []string{
			`C:\Windows\Fonts\msyh.ttc`,
			`C:\Windows\Fonts\simhei.ttf`,
			`C:\Windows\Fonts\msyhbd.ttc`,
		}
	case "darwin":
		return []string{
			"/System/Library/Fonts/PingFang.ttc",
			"/System/Library/Fonts/STHeiti Light.ttc",
			"/Library/Fonts/Arial Unicode.ttf",
		}
	default:
		return []string{
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/opentype/noto/NotoSansCJKsc-Regular.otf",
			"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		}
	}
}

// loadFile 解析单个字体文件; TTC/OTC 集合取第一个字体
func loadFile(path string, size float64) text.Face {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return nil
	}

	fontFile, err := parse(data)
	if err != nil {
		return nil
	}
	face, err := opentype.NewFace(fontFile, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil
	}
	return text.NewGoXFace(face)
}

// parse 优先按字体集合解析(兼容 TTF/OTF 单文件), 失败时按单字体解析
func parse(data []byte) (*opentype.Font, error) {
	collection, err := opentype.ParseCollection(data)
	if err == nil && collection.NumFonts() > 0 {
		return collection.Font(0)
	}
	return opentype.Parse(data)
}
