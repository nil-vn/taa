// Command admin is the operational administration entrypoint.
package main

import (
	"log/slog"
	"os"

	"recruitment-automation/internal/platform/config"
	"recruitment-automation/internal/platform/database"
)

func main() {
	if _, err := config.Load(); err != nil {
		slog.Error("invalid application configuration", "error", err)
		os.Exit(1)
	}
	// Migration and administrative commands are introduced by later WP-02 tasks.
	_ = database.DriverName
}
