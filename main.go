package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	_ "time/tzdata"

	"giveaway/api"
	"giveaway/configs"
	"giveaway/pkg/database"
	"giveaway/pkg/repo"
	"giveaway/pkg/service"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 1 {
		return errors.New("unexpected command-line arguments")
	}
	cfg, err := configs.Load()
	if err != nil {
		return err
	}
	start, cancelStart := context.WithTimeout(context.Background(), 30*time.Second)
	pool, err := database.Open(start, cfg)
	cancelStart()
	if err != nil {
		return err
	}
	defer func() { _ = pool.Close() }()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	s := service.New(ctx, repo.New(pool, cfg.Driver), cfg)
	s.StartMaintenance(ctx)
	if cfg.MemoryKey {
		slog.Info("private prize storage needs a persistent DATA_ENCRYPTION_KEY")
	}
	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod: true, LogURIPath: true, LogStatus: true, LogLatency: true, LogRequestID: true, HandleError: true,
		LogValuesFunc: func(_ *echo.Context, v middleware.RequestLoggerValues) error {
			slog.Info("http", "method", v.Method, "uri", v.URIPath, "status", v.Status, "latency_ms", v.Latency.Milliseconds(), "request_id", v.RequestID)
			return nil
		},
	}))
	static := "static"
	if _, err := os.Stat(static); errors.Is(err, os.ErrNotExist) {
		if _, err := os.Stat("web/dist/client/index.html"); err == nil {
			static = "web/dist/client"
		} else if executable, err := os.Executable(); err == nil {
			static = filepath.Join(filepath.Dir(executable), "static")
		}
	}
	api.Routes(e, s, static)
	httpServer := &http.Server{Addr: cfg.Address, Handler: e, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	ended := make(chan error, 1)
	go func() { slog.Info("listening", "address", cfg.Address); ended <- httpServer.ListenAndServe() }()
	select {
	case err := <-ended:
		stop()
		s.Wait()
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := httpServer.Shutdown(shutdown)
		if err != nil {
			_ = httpServer.Close()
		}
		s.Wait()
		return err
	}
	return nil
}
