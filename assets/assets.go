package assets

import "embed"

// FS 保存发布版所需的全部静态资源
//
//go:embed audio locale/*.json
var FS embed.FS
