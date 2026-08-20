// Package httpapi 把 engine 暴露为 HTTP 服务，并提供内嵌运维页。
package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/Bz-Lxt/schemavault/engine"
	"github.com/Bz-Lxt/schemavault/web"
)

// Server 是 HTTP 服务句柄，持有引擎与监听配置。
type Server struct {
	registry *engine.Registry
	addr     string
	http     *http.Server
}

// New 用引擎与监听地址构造服务，注册路由。
func New(reg *engine.Registry, addr string) *Server {
	if addr == "" {
		addr = ":8080"
	}
	s := &Server{registry: reg, addr: addr}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/subjects", s.handleSubjects)
	mux.HandleFunc("/v1/compat", s.handleCompat)
	mux.HandleFunc("/v1/versions", s.handleVersions)
	mux.HandleFunc("/v1/recent", s.handleRecent)
	mux.HandleFunc("/", s.handleIndex)
	s.http = &http.Server{
		Addr:              addr,
		Handler:           recoverer(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return s
}

// ListenAndServe 启动 HTTP 服务。
func (s *Server) ListenAndServe() error { return s.http.ListenAndServe() }

// Shutdown 优雅关闭。
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

// Handler 暴露底层处理器，便于测试用 httptest 直接调用。
func (s *Server) Handler() http.Handler { return s.http.Handler }

// Addr 返回监听地址。
func (s *Server) Addr() string { return s.addr }

// indexHTML 缓存内嵌运维页内容，避免每次请求重复拷贝。
var indexHTML = web.IndexHTML()
