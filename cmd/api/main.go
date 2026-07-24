// Command api is the HTTP API entrypoint.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"

	"recruitment-automation/db/migrations"
	"recruitment-automation/internal/platform/clock"
	"recruitment-automation/internal/platform/config"
	"recruitment-automation/internal/platform/database"
	"recruitment-automation/internal/platform/httpx"
	"recruitment-automation/internal/platform/idgen"
	"recruitment-automation/internal/platform/logging"
	"recruitment-automation/internal/platform/observability"
)

func main() {
	bootstrapLogger, _ := logging.NewJSON(os.Stderr, "info", "api")
	cfg, err := config.Load()
	if err != nil {
		bootstrapLogger.Error("invalid application configuration", "error", err)
		os.Exit(1)
	}
	logger, err := logging.NewJSON(os.Stderr, string(cfg.Observability.LogLevel), "api")
	if err != nil {
		slog.Error("invalid logging configuration", "error", err)
		os.Exit(1)
	}
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg, logger); err != nil {
		logger.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	runtime, err := database.Open(ctx, database.DefaultOptions(cfg.Database.Path))
	if err != nil {
		return err
	}
	defer func() {
		if err := runtime.Close(); err != nil {
			logger.Error("close API database", "error", err)
		}
	}()

	metrics := observability.NewRegistry(cfg.Observability.MetricsEnabled)
	router, err := httpx.NewRouter(httpx.Options{
		IDGenerator:    idgen.NewUUIDGenerator(),
		Logger:         logger,
		BodyLimit:      cfg.Limits.BodyBytes,
		AllowedOrigins: cfg.HTTP.AllowedOrigins,
		RequestTimeout: cfg.Limits.RequestTimeout,
		Production:     cfg.Mode == config.ModeProduction,
		Metrics:        metrics,
	})
	if err != nil {
		return err
	}

	readinessDatabase, err := database.NewSchemaReadinessChecker(runtime, migrations.Files)
	if err != nil {
		return err
	}
	health, err := observability.NewHealthService("api", clock.NewSystemClock(), readinessDatabase)
	if err != nil {
		return err
	}
	router.Route("/api/v1", func(api chi.Router) {
		err = httpx.RegisterHealthRoutes(api, health)
	})
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              cfg.HTTP.Address,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	shutdownResult := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Limits.ShutdownTimeout)
		defer cancel()
		shutdownResult <- server.Shutdown(shutdownCtx)
	}()

	logger.Info("API listening", "address", cfg.HTTP.Address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	if err := <-shutdownResult; err != nil {
		return err
	}
	return nil
}
