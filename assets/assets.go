package assets

import (
	"os"
	"path/filepath"
)

// DefaultName 是外部资源包的默认文件名
const DefaultName = "assets.pak"

// EnvPath 是覆盖资源包路径的环境变量名
const EnvPath = "MORLD_ASSETS"

// DefaultPath 按优先级解析资源包路径: 环境变量, 可执行文件同目录, 当前目录及其 bin 子目录
func DefaultPath() string {
	if p := os.Getenv(EnvPath); p != "" {
		return p
	}
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), DefaultName)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	for _, p := range []string{DefaultName, filepath.Join("bin", DefaultName)} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return filepath.Join("bin", DefaultName)
}
