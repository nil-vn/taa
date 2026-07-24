// Command admin is the operational administration entrypoint.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"

	"recruitment-automation/db/migrations"
	"recruitment-automation/internal/platform/config"
	"recruitment-automation/internal/platform/database"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		slog.Error("admin command failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, output io.Writer) error {
	if len(args) == 0 || args[0] != "migrate" || len(args) > 2 {
		return errors.New("usage: admin migrate [status]")
	}
	if len(args) == 2 && args[1] != "status" {
		return errors.New("usage: admin migrate [status]; migrations are forward-only")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	runtime, err := database.Open(ctx, database.DefaultOptions(cfg.Database.Path))
	if err != nil {
		return err
	}
	defer func() {
		if err := runtime.Close(); err != nil {
			slog.Error("close database after admin command", "error", err)
		}
	}()

	migrator, err := database.NewMigrator(runtime.SQLDB(), migrations.Files)
	if err != nil {
		return err
	}

	if len(args) == 2 {
		statuses, err := migrator.Status(ctx)
		if err != nil {
			return err
		}
		for _, status := range statuses {
			appliedAt := "-"
			if !status.AppliedAt.IsZero() {
				appliedAt = status.AppliedAt.Format("2006-01-02T15:04:05Z")
			}
			if _, err := fmt.Fprintf(
				output,
				"version=%05d state=%s applied_at=%s\n",
				status.Version,
				status.State,
				appliedAt,
			); err != nil {
				return fmt.Errorf("write migration status: %w", err)
			}
		}
		return nil
	}

	summary, err := migrator.Up(ctx)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(
		output,
		"applied=%d current_version=%05d\n",
		summary.Applied,
		summary.CurrentVersion,
	); err != nil {
		return fmt.Errorf("write migration result: %w", err)
	}
	return nil
}
