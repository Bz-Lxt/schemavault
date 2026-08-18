// Package config 提供引擎与服务的配置归一化。
package config

import (
	"fmt"
	"os"
	"strings"
)

// Config 是服务级配置。
type Config struct {
	// Dir 是数据目录，存放 schema.sqlite 与 journal.wal。
	Dir string
	// Addr 是 HTTP 监听地址。
	Addr string
	// Port 是宿主映射端口，用于自检输出。
	Port string
}

// FromEnv 从环境变量覆盖配置。env 前缀为 SCHEMAVAULT_。
func FromEnv(base Config) Config {
	if v := os.Getenv("SCHEMAVAULT_DIR"); v != "" {
		base.Dir = v
	}
	if v := os.Getenv("SCHEMAVAULT_ADDR"); v != "" {
		base.Addr = v
	}
	if v := os.Getenv("SCHEMAVAULT_PORT"); v != "" {
		base.Port = v
	}
	return base
}

// Normalize 归一化配置：补默认值并校验。
func Normalize(c Config) (Config, error) {
	c.Dir = strings.TrimSpace(c.Dir)
	if c.Dir == "" {
		c.Dir = "data"
	}
	c.Addr = strings.TrimSpace(c.Addr)
	if c.Addr == "" {
		c.Addr = ":8080"
	}
	if !strings.Contains(c.Addr, ":") {
		return c, fmt.Errorf("addr must include port: %q", c.Addr)
	}
	if err := ValidateAddr(c.Addr); err != nil {
		return c, err
	}
	return c, nil
}
