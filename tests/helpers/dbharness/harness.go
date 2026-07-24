package dbharness

import (
	"context"
	"database/sql"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type TestingT interface {
	Cleanup(func())
	Fatalf(format string, args ...any)
	Helper()
	TempDir() string
}

type Migrator func(context.Context, *sql.DB) error

func Open(t TestingT, migrate Migrator) *sql.DB {
	t.Helper()

	databasePath := filepath.Join(t.TempDir(), "test.db")
	database, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	database.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = database.Close() })

	for _, pragma := range []string{
		"PRAGMA foreign_keys = ON",
		"PRAGMA journal_mode = WAL",
		"PRAGMA busy_timeout = 5000",
	} {
		if _, err := database.ExecContext(context.Background(), pragma); err != nil {
			t.Fatalf("configure test database with %q: %v", pragma, err)
		}
	}

	if migrate != nil {
		if err := migrate(context.Background(), database); err != nil {
			t.Fatalf("migrate test database: %v", err)
		}
	}

	return database
}
