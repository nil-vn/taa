package integration_test

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"recruitment-automation/db/migrations"
	platformdatabase "recruitment-automation/internal/platform/database"
)

// NFR-MIGRATION-007
func TestAnonymousAuditActorMigrationPreservesExistingAuditEvents(t *testing.T) {
	runtime := openDatabaseRuntime(t, "anonymous-audit-upgrade.db", platformdatabase.DefaultBusyTimeout)
	versionTwoFiles := fstest.MapFS{}
	for _, filename := range []string{"00001_baseline.sql", "00002_audit_events.sql"} {
		data, err := fs.ReadFile(migrations.Files, filename)
		if err != nil {
			t.Fatalf("read embedded migration %s: %v", filename, err)
		}
		versionTwoFiles[filename] = &fstest.MapFile{Data: data}
	}
	versionTwoMigrator, err := platformdatabase.NewMigrator(runtime.SQLDB(), versionTwoFiles)
	if err != nil {
		t.Fatalf("create version-two migrator: %v", err)
	}
	if summary, err := versionTwoMigrator.Up(context.Background()); err != nil {
		t.Fatalf("migrate through version two: %v", err)
	} else if summary.CurrentVersion != 2 {
		t.Fatalf("version-two summary = %+v", summary)
	}

	_, err = runtime.SQLDB().ExecContext(
		context.Background(),
		`INSERT INTO audit_events (
			id, tenant_id, actor_type, actor_id, action, resource_type,
			resource_id, request_id, changes_json, created_at
		) VALUES (
			'audit-before-v3', 'tenant-001', 'staff', 'user-001',
			'application.changed', 'application', 'application-001',
			'request-before-v3', '{}', '2026-07-24T00:00:00Z'
		)`,
	)
	if err != nil {
		t.Fatalf("insert version-two audit event: %v", err)
	}

	currentMigrator, err := platformdatabase.NewMigrator(runtime.SQLDB(), migrations.Files)
	if err != nil {
		t.Fatalf("create current migrator: %v", err)
	}
	if summary, err := currentMigrator.Up(context.Background()); err != nil {
		t.Fatalf("apply anonymous actor migration: %v", err)
	} else if summary.Applied != 1 || summary.CurrentVersion != 3 {
		t.Fatalf("upgrade summary = %+v, want one migration through version 3", summary)
	}

	var (
		actorType string
		actorID   string
	)
	err = runtime.SQLDB().QueryRowContext(
		context.Background(),
		`SELECT actor_type, actor_id FROM audit_events WHERE id = 'audit-before-v3'`,
	).Scan(&actorType, &actorID)
	if err != nil {
		t.Fatalf("query preserved audit event: %v", err)
	}
	if actorType != "staff" || actorID != "user-001" {
		t.Fatalf("preserved audit actor = %q/%q", actorType, actorID)
	}
}

// NFR-MIGRATION-001
func TestMigrationRunnerCreatesVersionTableAndAppliesEmbeddedMigrationsIdempotently(t *testing.T) {
	runtime := openDatabaseRuntime(t, "migration.db", platformdatabase.DefaultBusyTimeout)
	migrator, err := platformdatabase.NewMigrator(runtime.SQLDB(), migrations.Files)
	if err != nil {
		t.Fatalf("create migrator: %v", err)
	}

	before, err := migrator.Status(context.Background())
	if err != nil {
		t.Fatalf("read status before migration: %v", err)
	}
	if len(before) != 3 ||
		before[0].Version != 1 ||
		before[1].Version != 2 ||
		before[2].Version != 3 ||
		before[0].State != platformdatabase.MigrationPending ||
		before[1].State != platformdatabase.MigrationPending ||
		before[2].State != platformdatabase.MigrationPending {
		t.Fatalf("status before migration = %+v, want versions 1 through 3 pending", before)
	}

	first, err := migrator.Up(context.Background())
	if err != nil {
		t.Fatalf("apply embedded migrations: %v", err)
	}
	if first.Applied != 3 || first.CurrentVersion != 3 {
		t.Fatalf("first migration summary = %+v, want three migrations through version 3", first)
	}

	second, err := migrator.Up(context.Background())
	if err != nil {
		t.Fatalf("reapply baseline migration: %v", err)
	}
	if second.Applied != 0 || second.CurrentVersion != 3 {
		t.Fatalf("second migration summary = %+v, want no-op at version 3", second)
	}

	var applied int
	err = runtime.SQLDB().QueryRow(
		`SELECT COUNT(*) FROM schema_versions WHERE version_id = 1 AND is_applied = 1`,
	).Scan(&applied)
	if err != nil {
		t.Fatalf("query schema version table: %v", err)
	}
	if applied != 1 {
		t.Fatalf("applied schema version rows = %d, want 1", applied)
	}

	after, err := migrator.Status(context.Background())
	if err != nil {
		t.Fatalf("read status after migration: %v", err)
	}
	if len(after) != 3 ||
		after[0].State != platformdatabase.MigrationApplied ||
		after[1].State != platformdatabase.MigrationApplied ||
		after[2].State != platformdatabase.MigrationApplied {
		t.Fatalf("status after migration = %+v, want versions 1 through 3 applied", after)
	}
}

// NFR-MIGRATION-002
func TestMigrationRunnerRollsBackFailedMigration(t *testing.T) {
	runtime := openDatabaseRuntime(t, "failed-migration.db", platformdatabase.DefaultBusyTimeout)
	migrationFiles := fstest.MapFS{
		"00001_fails.sql": {
			Data: []byte(`-- +goose Up
CREATE TABLE must_be_rolled_back (id INTEGER PRIMARY KEY);
THIS IS NOT VALID SQL;
`),
		},
	}

	migrator, err := platformdatabase.NewMigrator(runtime.SQLDB(), migrationFiles)
	if err != nil {
		t.Fatalf("create failing migrator: %v", err)
	}
	if _, err := migrator.Up(context.Background()); err == nil {
		t.Fatal("failing migration succeeded")
	}

	var tableCount int
	err = runtime.SQLDB().QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'must_be_rolled_back'`,
	).Scan(&tableCount)
	if err != nil {
		t.Fatalf("query rolled-back table: %v", err)
	}
	if tableCount != 0 {
		t.Fatalf("rolled-back table count = %d, want 0", tableCount)
	}

	var appliedVersions int
	err = runtime.SQLDB().QueryRow(
		`SELECT COUNT(*) FROM schema_versions WHERE version_id > 0 AND is_applied = 1`,
	).Scan(&appliedVersions)
	if err != nil {
		t.Fatalf("query failed schema versions: %v", err)
	}
	if appliedVersions != 0 {
		t.Fatalf("applied versions after failure = %d, want 0", appliedVersions)
	}
}

// NFR-MIGRATION-005
func TestFailedMigrationLeavesSchemaNotReady(t *testing.T) {
	runtime := openDatabaseRuntime(t, "failed-readiness-migration.db", platformdatabase.DefaultBusyTimeout)
	migrationFiles := fstest.MapFS{
		"00001_succeeds.sql": {
			Data: []byte(`-- +goose Up
CREATE TABLE migration_one_succeeded (id INTEGER PRIMARY KEY);
`),
		},
		"00002_fails.sql": {
			Data: []byte(`-- +goose Up
THIS IS NOT VALID SQL;
`),
		},
	}

	migrator, err := platformdatabase.NewMigrator(runtime.SQLDB(), migrationFiles)
	if err != nil {
		t.Fatalf("create failing migrator: %v", err)
	}
	if _, err := migrator.Up(context.Background()); err == nil {
		t.Fatal("failing migration succeeded")
	}

	checker, err := platformdatabase.NewSchemaReadinessChecker(runtime, migrationFiles)
	if err != nil {
		t.Fatalf("create schema readiness checker: %v", err)
	}
	if err := checker.Health(context.Background()); err == nil {
		t.Fatal("schema became ready after a failed migration")
	}
}

// NFR-MIGRATION-003
func TestAdminMigrateCommandAppliesEmbeddedForwardOnlyMigrations(t *testing.T) {
	repositoryRoot, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatalf("resolve repository root: %v", err)
	}
	binaryPath := filepath.Join(t.TempDir(), "admin")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", binaryPath, "./cmd/admin")
	build.Dir = repositoryRoot
	build.Env = commandEnvironment(t, "")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build admin command: %v\n%s", err, output)
	}

	databasePath := filepath.Join(t.TempDir(), "admin.db")
	first := runAdminCommand(t, binaryPath, databasePath, "migrate")
	if !strings.Contains(first, "applied=3 current_version=00003") {
		t.Fatalf("first migrate output = %q", first)
	}

	second := runAdminCommand(t, binaryPath, databasePath, "migrate")
	if !strings.Contains(second, "applied=0 current_version=00003") {
		t.Fatalf("second migrate output = %q", second)
	}

	status := runAdminCommand(t, binaryPath, databasePath, "migrate", "status")
	if !strings.Contains(status, "version=00001 state=applied") ||
		!strings.Contains(status, "version=00002 state=applied") ||
		!strings.Contains(status, "version=00003 state=applied") {
		t.Fatalf("migration status output = %q", status)
	}

	command := exec.Command(binaryPath, "migrate", "down")
	command.Env = commandEnvironment(t, databasePath)
	output, err := command.CombinedOutput()
	if err == nil {
		t.Fatalf("forward-only command accepted down migration: %s", output)
	}
	if !strings.Contains(string(output), "migrations are forward-only") {
		t.Fatalf("down rejection output = %q", output)
	}
}

func runAdminCommand(t *testing.T, binaryPath, databasePath string, args ...string) string {
	t.Helper()

	command := exec.Command(binaryPath, args...)
	command.Env = commandEnvironment(t, databasePath)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("run admin %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	return string(output)
}

func commandEnvironment(t *testing.T, databasePath string) []string {
	t.Helper()

	environment := make([]string, 0, len(os.Environ())+8)
	for _, variable := range os.Environ() {
		name, _, _ := strings.Cut(variable, "=")
		if strings.HasPrefix(name, "APP_") || name == "GOROOT" || name == "GOCACHE" {
			continue
		}
		environment = append(environment, variable)
	}
	environment = append(
		environment,
		"GOCACHE="+filepath.Join(t.TempDir(), "go-build-cache"),
		"APP_MODE=test",
		"APP_DB_PATH="+databasePath,
		"APP_COOKIE_HASH_KEY=synthetic-test-hash-key-with-at-least-32-characters",
		"APP_COOKIE_BLOCK_KEY=0123456789abcdef0123456789abcdef",
		"APP_STORAGE_DRIVER=filesystem",
		"APP_STORAGE_PATH="+filepath.Join(t.TempDir(), "files"),
	)
	return environment
}
