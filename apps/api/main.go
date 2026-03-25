package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/edgepoint/edgepoint/internal/config"
	"github.com/edgepoint/edgepoint/internal/db"
	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/httpapi"
	"github.com/edgepoint/edgepoint/internal/migrate"
	"github.com/edgepoint/edgepoint/internal/observability"
	"github.com/edgepoint/edgepoint/internal/storage"
	"github.com/hibiken/asynq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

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
		slog.Error("db pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	q := sqlcdb.New(pool)

	var store *storage.Client
	if cfg.MinIOEndpoint != "" {
		s, err := storage.New(ctx, cfg.MinIOEndpoint, cfg.MinIOAccessKey, cfg.MinIOSecretKey, cfg.MinIOBucket, cfg.MinIOUseSSL)
		if err != nil {
			slog.Error("minio", "err", err)
			os.Exit(1)
		}
		if err := s.EnsureBucket(ctx); err != nil {
			slog.Warn("bucket create", "err", err)
		}
		store = s
	}

	var asynqClient *asynq.Client
	if cfg.RedisAddr != "" {
		asynqClient = asynq.NewClient(asynq.RedisClientOpt{Addr: cfg.RedisAddr})
		defer asynqClient.Close()
	}

	deps := httpapi.Deps{
		Q:                q,
		Asynq:            asynqClient,
		BootstrapToken:   cfg.AgentBootstrapToken,
		Store:            store,
		DefaultProjectID: cfg.DefaultProjectID,
	}
	h := httpapi.New(deps)

	apiSrv := &http.Server{Addr: cfg.APIAddr, Handler: h}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = apiSrv.Shutdown(shutdownCtx)
	}()

	go func() {
		t := time.NewTicker(10 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				bg := context.Background()
				n, err := q.CountActiveExecutions(bg)
				if err == nil {
					observability.ActiveExecutions.Set(float64(n))
				}
				rows, err := q.CountRunsByStatus(bg)
				if err == nil {
					for _, r := range rows {
						observability.RunsByStatus.WithLabelValues(string(r.Status)).Set(float64(r.Cnt))
					}
				}
			}
		}
	}()

	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.Handler())
	metricsSrv := &http.Server{Addr: cfg.MetricsAddr, Handler: metricsMux}
	go func() {
		if err := metricsSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("metrics", "err", err)
		}
	}()
	go func() {
		<-ctx.Done()
		_ = metricsSrv.Close()
	}()

	slog.Info("api listening", "addr", cfg.APIAddr, "metrics", cfg.MetricsAddr)
	if err := apiSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("api", "err", err)
		os.Exit(1)
	}
}
