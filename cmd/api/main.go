// Command api is the HTTP API entrypoint.
package main

import (
	"log/slog"
	"os"

	"recruitment-automation/internal/platform/config"
	"recruitment-automation/internal/platform/httpx"
	"recruitment-automation/internal/platform/idgen"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid application configuration", "error", err)
		os.Exit(1)
	}
	if _, err := httpx.NewRouter(httpx.Options{
		IDGenerator:    idgen.NewUUIDGenerator(),
		Logger:         slog.Default(),
		BodyLimit:      cfg.Limits.BodyBytes,
		AllowedOrigins: cfg.HTTP.AllowedOrigins,
		RequestTimeout: cfg.Limits.RequestTimeout,
		Production:     cfg.Mode == config.ModeProduction,
	}); err != nil {
		slog.Error("invalid HTTP middleware configuration", "error", err)
		os.Exit(1)
	}
	// Server lifecycle and domain routes are introduced by later WP-02 tasks.
}
