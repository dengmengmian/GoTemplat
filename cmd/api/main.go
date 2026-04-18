// Package main is the application entry point that loads configuration, bootstraps dependencies, and starts the HTTP server.
package main

// 本文件是应用入口，负责加载配置、启动 HTTP 服务并处理优雅退出。

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"gotribe/internal/bootstrap"
	"gotribe/internal/config"
	applog "gotribe/internal/logger"
)

// main 负责加载配置并启动应用服务。
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	app, err := bootstrap.NewApp(cfg)
	if err != nil {
		log.Fatalf("bootstrap app: %v", err)
	}

	go func() {
		applog.Info(context.Background(), "http server starting", "address", cfg.Server.Address())
		if err := app.Run(); err != nil && err != http.ErrServerClosed {
			applog.Error(context.Background(), "http server stopped unexpectedly", "err", err)
			log.Fatalf("run server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout())
	defer cancel()

	if err := app.Shutdown(ctx); err != nil {
		applog.Error(context.Background(), "shutdown server failed", "err", err)
		log.Fatalf("shutdown server: %v", err)
	}

	applog.Info(context.Background(), "http server stopped")
}
