package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/xrlnewman/crmflow-admin/server/internal/config"
	"github.com/xrlnewman/crmflow-admin/server/internal/platform/cache"
	"github.com/xrlnewman/crmflow-admin/server/internal/platform/database"
	"github.com/xrlnewman/crmflow-admin/server/internal/transport/httpapi"
)

func main() {
	cfg := config.Load()
	deps := httpapi.Dependencies{}
	if db, err := database.Open(cfg.DatabaseDSN); err != nil {
		slog.Warn("MySQL 未连接，使用内存演示模式", "error", err)
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err = database.Ping(ctx, db)
		cancel()
		if err != nil {
			slog.Warn("MySQL 未连接，使用内存演示模式", "error", err)
			_ = db.Close()
		} else {
			deps.DB = db
			defer db.Close()
			slog.Info("CRMFlow MySQL 已连接")
		}
	}
	redisLocker := cache.NewRedisLocker(cfg.RedisAddr, cfg.RedisDB)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	if err := redisLocker.Ping(ctx); err != nil {
		slog.Warn("Redis 未连接，使用无锁演示模式", "error", err)
	} else {
		deps.Redis = redisLocker
	}
	cancel()
	server := &http.Server{Addr: cfg.Addr, Handler: httpapi.NewRouterWithDeps(cfg, deps), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		slog.Info("CRMFlow API 已启动", "addr", cfg.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP 服务异常", "error", err)
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = server.Shutdown(shutdownCtx)
}


