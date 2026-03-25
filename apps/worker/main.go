package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/edgepoint/edgepoint/internal/config"
	"github.com/edgepoint/edgepoint/internal/db"
	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/migrate"
	"github.com/edgepoint/edgepoint/internal/queue"
	"github.com/edgepoint/edgepoint/internal/worker"
	"github.com/hibiken/asynq"
)

func main() {
	cfg := config.Load()
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	migDir := cfg.MigrationsDir
	if !filepath.IsAbs(migDir) {
		if wd, err := os.Getwd(); err == nil {
			migDir = filepath.Join(wd, migDir)
		}
	}
	if err := migrate.Up(cfg.DatabaseURL, migDir); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("db", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	q := sqlcdb.New(pool)
	h := worker.NewHandler(q)

	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: cfg.RedisAddr},
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"default": 10,
			},
		},
	)
	mux := asynq.NewServeMux()
	mux.HandleFunc(queue.TypeProvisionRunTarget, h.ProcessTask)
	mux.HandleFunc(queue.TypeFinalizeRun, h.ProcessTask)
	mux.HandleFunc(queue.TypeCancelRun, h.ProcessTask)

	go func() {
		<-ctx.Done()
		srv.Shutdown()
	}()

	slog.Info("worker listening", "redis", cfg.RedisAddr)
	if err := srv.Run(mux); err != nil {
		slog.Error("worker", "err", err)
		os.Exit(1)
	}
}
