package database

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
)

// SchemaReadinessChecker verifies that the database is reachable and has
// exactly the migration set embedded in the running application. It never
// applies or repairs migrations; deployment tooling must run those separately.
type SchemaReadinessChecker struct {
	runtime          *Runtime
	expectedVersions []int64
}

// NewSchemaReadinessChecker creates a non-mutating schema readiness check from
// the same embedded migration filesystem used by the admin command.
func NewSchemaReadinessChecker(
	runtime *Runtime,
	migrationFiles fs.FS,
) (*SchemaReadinessChecker, error) {
	if runtime == nil {
		return nil, errors.New("schema readiness runtime is required")
	}
	versions, err := migrationVersions(migrationFiles)
	if err != nil {
		return nil, err
	}
	if len(versions) == 0 {
		return nil, errors.New("schema readiness requires at least one migration")
	}
	return &SchemaReadinessChecker{
		runtime:          runtime,
		expectedVersions: versions,
	}, nil
}

// Health reports an error for a missing, behind, ahead or malformed migration
// history. The query is read-only so API startup cannot mutate schema state.
func (checker *SchemaReadinessChecker) Health(ctx context.Context) error {
	if checker == nil || checker.runtime == nil {
		return errors.New("schema readiness checker is not configured")
	}
	if err := checker.runtime.Health(ctx); err != nil {
		return err
	}

	rows, err := checker.runtime.database.QueryContext(
		ctx,
		`SELECT version_id, is_applied
		 FROM schema_versions
		 WHERE version_id > 0
		 ORDER BY id`,
	)
	if err != nil {
		return fmt.Errorf("read schema migration history: %w", err)
	}
	defer rows.Close()

	applied := make(map[int64]bool, len(checker.expectedVersions))
	for rows.Next() {
		var version int64
		var isApplied bool
		if err := rows.Scan(&version, &isApplied); err != nil {
			return fmt.Errorf("scan schema migration history: %w", err)
		}
		applied[version] = isApplied
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate schema migration history: %w", err)
	}

	expected := make(map[int64]struct{}, len(checker.expectedVersions))
	for _, version := range checker.expectedVersions {
		expected[version] = struct{}{}
		if !applied[version] {
			return fmt.Errorf("schema migration %05d is not applied", version)
		}
	}
	for version, isApplied := range applied {
		if _, known := expected[version]; !known && isApplied {
			return fmt.Errorf("schema migration %05d is newer than this application", version)
		}
	}
	return nil
}

func migrationVersions(migrationFiles fs.FS) ([]int64, error) {
	if migrationFiles == nil {
		return nil, errors.New("schema readiness migration filesystem is required")
	}
	names, err := fs.Glob(migrationFiles, "*.sql")
	if err != nil {
		return nil, fmt.Errorf("list schema migrations: %w", err)
	}

	versions := make([]int64, 0, len(names))
	seen := make(map[int64]struct{}, len(names))
	for _, name := range names {
		base := path.Base(name)
		prefix, _, found := strings.Cut(base, "_")
		if !found || prefix == "" {
			return nil, fmt.Errorf("schema migration filename %q has no numeric prefix", base)
		}
		version, err := strconv.ParseInt(prefix, 10, 64)
		if err != nil || version <= 0 {
			return nil, fmt.Errorf("schema migration filename %q has an invalid version", base)
		}
		if _, exists := seen[version]; exists {
			return nil, fmt.Errorf("schema migration version %05d is duplicated", version)
		}
		seen[version] = struct{}{}
		versions = append(versions, version)
	}
	sort.Slice(versions, func(i, j int) bool {
		return versions[i] < versions[j]
	})
	return versions, nil
}
