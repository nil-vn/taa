package database

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/pressly/goose/v3"
)

const (
	// SchemaVersionTable is the application-owned migration history table.
	SchemaVersionTable = "schema_versions"

	MigrationPending = "pending"
	MigrationApplied = "applied"
)

// MigrationSummary describes the result of applying all pending migrations.
type MigrationSummary struct {
	Applied        int
	CurrentVersion int64
}

// MigrationStatus describes one migration without exposing provider-specific types.
type MigrationStatus struct {
	Version   int64
	State     string
	AppliedAt time.Time
}

// Migrator applies embedded, versioned SQLite migrations in the forward direction.
type Migrator struct {
	provider *goose.Provider
}

// NewMigrator creates a migration runner for a managed SQLite database.
func NewMigrator(database *sql.DB, migrationFiles fs.FS) (*Migrator, error) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	provider, err := goose.NewProvider(
		goose.DialectSQLite3,
		database,
		migrationFiles,
		goose.WithTableName(SchemaVersionTable),
		goose.WithDisableGlobalRegistry(true),
		goose.WithSlog(logger),
	)
	if err != nil {
		return nil, fmt.Errorf("create sqlite migration provider: %w", err)
	}

	return &Migrator{provider: provider}, nil
}

// Up applies all pending migrations. Repeated calls are idempotent.
func (migrator *Migrator) Up(ctx context.Context) (MigrationSummary, error) {
	results, err := migrator.provider.Up(ctx)
	if err != nil {
		return MigrationSummary{}, fmt.Errorf("apply sqlite migrations: %w", err)
	}

	version, err := migrator.provider.GetDBVersion(ctx)
	if err != nil {
		return MigrationSummary{}, fmt.Errorf("read sqlite schema version: %w", err)
	}

	return MigrationSummary{
		Applied:        len(results),
		CurrentVersion: version,
	}, nil
}

// Status returns every known migration and whether it has been applied.
func (migrator *Migrator) Status(ctx context.Context) ([]MigrationStatus, error) {
	providerStatuses, err := migrator.provider.Status(ctx)
	if err != nil {
		return nil, fmt.Errorf("read sqlite migration status: %w", err)
	}

	statuses := make([]MigrationStatus, 0, len(providerStatuses))
	for _, status := range providerStatuses {
		statuses = append(statuses, MigrationStatus{
			Version:   status.Source.Version,
			State:     string(status.State),
			AppliedAt: status.AppliedAt.UTC(),
		})
	}
	return statuses, nil
}
