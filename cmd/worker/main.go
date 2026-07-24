// Command worker is the background job worker entrypoint.
package main

import (
	"log/slog"
	"os"

	"recruitment-automation/internal/platform/config"
)

func main() {
	if _, err := config.Load(); err != nil {
		slog.Error("invalid application configuration", "error", err)
		os.Exit(1)
	}
	// Worker lifecycle is introduced by WP-04.
}
