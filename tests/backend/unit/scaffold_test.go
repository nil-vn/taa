package unit_test

import (
	"database/sql"
	"io"
	"log/slog"
	"slices"
	"testing"
	"time"

	"recruitment-automation/internal/platform/database"
	"recruitment-automation/internal/platform/httpx"
	"recruitment-automation/internal/platform/idgen"
)

// NFR-PLATFORM-001
func TestGivenGoWorkspaceWhenRouterIsCreatedThenChiRouterIsAvailable(t *testing.T) {
	t.Parallel()

	router, err := httpx.NewRouter(httpx.Options{
		IDGenerator:    idgen.NewUUIDGenerator(),
		Logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		BodyLimit:      1 << 20,
		RequestTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("create router: %v", err)
	}
	if router == nil {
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
