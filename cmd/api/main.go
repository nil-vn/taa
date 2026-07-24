// Command api is the HTTP API entrypoint.
package main

import (
	"log/slog"
	"os"

	"recruitment-automation/internal/platform/config"
	"recruitment-automation/internal/platform/httpx"
)

func main() {
	if _, err := config.Load(); err != nil {
		slog.Error("invalid application configuration", "error", err)
		os.Exit(1)
	}
	// Server lifecycle and routes are introduced by later WP-02 tasks.
	_ = httpx.NewRouter()
}
