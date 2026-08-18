// Package main 是 schemavault 的服务入口，做薄封装：解析配置、打开引擎、
// 启动 HTTP 服务并响应信号优雅关闭。
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Bz-Lxt/schemavault/config"
	"github.com/Bz-Lxt/schemavault/engine"
	"github.com/Bz-Lxt/schemavault/httpapi"
)

func main() {
	var (
		dir  = flag.String("data", "data", "data directory")
		addr = flag.String("addr", ":8080", "listen address")
		port = flag.String("port", "18112", "host port")
	)
	flag.Parse()
	cfg, err := config.Normalize(config.FromEnv(config.Config{
		Dir:  *dir,
		Addr: *addr,
		Port: *port,
	}))
	if err != nil {
		log.Fatal(err)
	}
	reg, err := engine.Open(cfg.Dir)
	if err != nil {
		log.Fatal(err)
	}
	defer reg.Close()
	srv := httpapi.New(reg, cfg.Addr)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	log.Printf("schemavault listen %s data=%s port=%s", cfg.Addr, cfg.Dir, cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
	}
}
