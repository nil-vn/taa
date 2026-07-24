package integration_test

import (
	"context"
	"database/sql"
	"testing"

	"recruitment-automation/tests/helpers/dbharness"
)

// NFR-TEST-002
func TestGivenDBHarnessWhenOpenedThenItUsesAnIsolatedMigratedSQLiteDatabase(t *testing.T) {
	database := dbharness.Open(t, func(ctx context.Context, database *sql.DB) error {
		_, err := database.ExecContext(ctx, `CREATE TABLE smoke_test (id INTEGER PRIMARY KEY)`)
		return err
	})

	if _, err := database.Exec(`INSERT INTO smoke_test DEFAULT VALUES`); err != nil {
		t.Fatalf("insert into migrated test database: %v", err)
	}

	var foreignKeys int
	if err := database.QueryRow(`PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil {
		t.Fatalf("read foreign_keys pragma: %v", err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d, want 1", foreignKeys)
	}
}
