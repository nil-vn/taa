package unit_test

import (
	"database/sql"
	"slices"
	"testing"

	"recruitment-automation/internal/platform/database"
	"recruitment-automation/internal/platform/httpx"
)

// NFR-PLATFORM-001
func TestGivenGoWorkspaceWhenRouterIsCreatedThenChiRouterIsAvailable(t *testing.T) {
	t.Parallel()

	if router := httpx.NewRouter(); router == nil {
		t.Fatal("expected a non-nil chi router")
	}
}

// NFR-PLATFORM-002
func TestGivenGoWorkspaceWhenDatabaseDriversAreListedThenSQLiteIsRegistered(t *testing.T) {
	t.Parallel()

	if !slices.Contains(sql.Drivers(), database.DriverName) {
		t.Fatalf("expected %q driver to be registered; got %v", database.DriverName, sql.Drivers())
	}
}
