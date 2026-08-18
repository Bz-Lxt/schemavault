// Package web 通过 embed.FS 内嵌运维页静态资源，
// 供 httpapi 在不依赖磁盘文件的情况下提供 / 页面。
package web

import "embed"

//go:embed index.html
var indexHTML []byte

//go:embed index.html
var indexFS embed.FS

// IndexHTML 返回运维页 HTML 内容。
func IndexHTML() []byte {
	out := make([]byte, len(indexHTML))
	copy(out, indexHTML)
	return out
}

// IndexFS 返回内嵌文件系统，便于 httpapi 用 fs.Sub 进一步组织。
func IndexFS() embed.FS {
	return indexFS
}
