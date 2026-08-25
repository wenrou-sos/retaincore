package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"retaincore/frontend"
	"retaincore/internal/clock"
	"retaincore/internal/config"
	"retaincore/internal/httpapi"
	"retaincore/internal/service"
	"retaincore/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("启动失败", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
	}
	setLogger(cfg.LogLevel)

	if err := os.MkdirAll(filepath.Dir(cfg.DatabasePath), 0o755); err != nil {
		return fmt.Errorf("创建数据目录失败: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	repo, err := store.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("打开存储失败: %w", err)
	}
	defer repo.Close()

	svc := service.New(service.Dependencies{
		Repository:       repo,
		Transactor:       repo,
		Clock:            clock.RealClock{},
		Purger:           service.LocalPurger{},
		MaxAttempts:      cfg.MaxAttempts,
		PurgeTimeout:     cfg.PurgeTimeout,
		Workers:          cfg.Workers,
		EvaluateInterval: cfg.EvaluateInterval,
		ExecuteInterval:  cfg.ExecuteInterval,
	})

	apiHandler := httpapi.NewHandler(svc)
	static := http.FileServer(http.FS(frontend.Files))
	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" || strings.HasPrefix(r.URL.Path, "/api/") {
			apiHandler.ServeHTTP(w, r)
			return
		}
		static.ServeHTTP(w, r)
	})

	go svc.Evaluator.Run(ctx)
	go svc.Executor.Run(ctx)

	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           root,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("RetainCore 已启动", "address", cfg.Address, "database", cfg.DatabasePath)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	signalCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		return fmt.Errorf("HTTP 服务异常退出: %w", err)
	case <-signalCtx.Done():
		slog.Info("收到退出信号，正在优雅关闭")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("关闭 HTTP 服务失败: %w", err)
	}
	slog.Info("已关闭 HTTP 服务")
	return nil
}

func setLogger(level string) {
	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slogLevel}))
	slog.SetDefault(logger)
}
