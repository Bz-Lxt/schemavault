package config

import (
	"path/filepath"
	"strings"
)

// DBPath 返回数据目录下 SQLite 文件路径。
func DBPath(dir string) string {
	return filepath.Join(dir, "schema.sqlite")
}

// WALPath 返回数据目录下日志文件路径。
func WALPath(dir string) string {
	return filepath.Join(dir, "journal.wal")
}

// CleanDir 规范化目录：去除首尾空白与多余分隔符。
func CleanDir(dir string) string {
	dir = strings.TrimSpace(dir)
	dir = filepath.Clean(dir)
	return dir
}

// SplitAddrPort 从 addr 提取端口字符串（不含冒号）。
func SplitAddrPort(addr string) string {
	_, port, ok := splitHostPort(addr)
	if !ok {
		return ""
	}
	return port
}
