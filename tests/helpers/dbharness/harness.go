package dbharness

import (
	"context"
	"database/sql"
	"path/filepath"

	platformdatabase "recruitment-automation/internal/platform/database"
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
	runtime, err := platformdatabase.Open(
		context.Background(),
		platformdatabase.DefaultOptions(databasePath),
	)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = runtime.Close() })

	if migrate != nil {
		if err := migrate(context.Background(), runtime.SQLDB()); err != nil {
			t.Fatalf("migrate test database: %v", err)
		}
	}

	return runtime.SQLDB()
}
