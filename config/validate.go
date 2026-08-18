package config

import (
	"fmt"
	"strconv"
	"strings"
)

// ValidateAddr 校验监听地址格式：[:port] 或 host:port。
func ValidateAddr(addr string) error {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return fmt.Errorf("empty addr")
	}
	if !strings.Contains(addr, ":") {
		return fmt.Errorf("addr must include port: %q", addr)
	}
	host, port, ok := splitHostPort(addr)
	if !ok {
		return fmt.Errorf("bad addr: %q", addr)
	}
	if port == "" {
		return fmt.Errorf("empty port in addr: %q", addr)
	}
	if p, err := strconv.Atoi(port); err != nil || p < 0 || p > 65535 {
		return fmt.Errorf("bad port in addr: %q", addr)
	}
	if host == "" {
		return nil
	}
	return nil
}

// splitHostPort 拆分 host:port，兼容 ":8080" 形式。
func splitHostPort(addr string) (host, port string, ok bool) {
	i := strings.LastIndex(addr, ":")
	if i < 0 {
		return "", "", false
	}
	return addr[:i], addr[i+1:], true
}

// ValidateDir 校验数据目录非空。
func ValidateDir(dir string) error {
	if strings.TrimSpace(dir) == "" {
		return fmt.Errorf("empty dir")
	}
	return nil
}
