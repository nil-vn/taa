package integration_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	platformdatabase "recruitment-automation/internal/platform/database"
)

// NFR-DATABASE-001
func TestDatabaseRuntimeConfiguresSQLiteForSingleWriter(t *testing.T) {
	runtime := openDatabaseRuntime(t, "runtime.db", platformdatabase.DefaultBusyTimeout)
	database := runtime.SQLDB()

	var journalMode string
	if err := database.QueryRow(`PRAGMA journal_mode`).Scan(&journalMode); err != nil {
		t.Fatalf("read journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal_mode = %q, want wal", journalMode)
	}

	var foreignKeys int
	if err := database.QueryRow(`PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil {
		t.Fatalf("read foreign_keys: %v", err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d, want 1", foreignKeys)
	}

	var busyTimeout int64
	if err := database.QueryRow(`PRAGMA busy_timeout`).Scan(&busyTimeout); err != nil {
		t.Fatalf("read busy_timeout: %v", err)
	}
	if busyTimeout != platformdatabase.DefaultBusyTimeout.Milliseconds() {
		t.Fatalf(
			"busy_timeout = %d, want %d",
			busyTimeout,
			platformdatabase.DefaultBusyTimeout.Milliseconds(),
		)
	}

	if maxOpen := database.Stats().MaxOpenConnections; maxOpen != 1 {
		t.Fatalf("max open connections = %d, want 1", maxOpen)
	}
}

// NFR-DATABASE-002
func TestDatabaseRuntimeEnforcesForeignKeys(t *testing.T) {
	runtime := openDatabaseRuntime(t, "foreign-keys.db", platformdatabase.DefaultBusyTimeout)
	database := runtime.SQLDB()

	if _, err := database.Exec(`
		CREATE TABLE parents (id INTEGER PRIMARY KEY);
		CREATE TABLE children (
			id INTEGER PRIMARY KEY,
			parent_id INTEGER NOT NULL REFERENCES parents(id)
		);
	`); err != nil {
		t.Fatalf("create foreign key fixture: %v", err)
	}

	if _, err := database.Exec(`INSERT INTO children (id, parent_id) VALUES (1, 404)`); err == nil {
		t.Fatal("insert with missing parent succeeded, want foreign key failure")
	}
}

// NFR-DATABASE-003
// NFR-CONCURRENCY-002
func TestDatabaseRuntimeTransactionCommitsAndRollsBack(t *testing.T) {
	runtime := openDatabaseRuntime(t, "transactions.db", platformdatabase.DefaultBusyTimeout)
	database := runtime.SQLDB()

	if _, err := database.Exec(`CREATE TABLE records (value TEXT NOT NULL)`); err != nil {
		t.Fatalf("create transaction fixture: %v", err)
	}

	if err := runtime.InTransaction(context.Background(), func(transaction platformdatabase.DBTX) error {
		_, err := transaction.ExecContext(
			context.Background(),
			`INSERT INTO records (value) VALUES ('committed')`,
		)
		return err
	}); err != nil {
		t.Fatalf("commit transaction: %v", err)
	}

	rollbackCause := errors.New("reject transaction")
	err := runtime.InTransaction(context.Background(), func(transaction platformdatabase.DBTX) error {
		if _, err := transaction.ExecContext(
			context.Background(),
			`INSERT INTO records (value) VALUES ('rolled back')`,
		); err != nil {
			return err
		}
		return rollbackCause
	})
	if !errors.Is(err, rollbackCause) {
		t.Fatalf("rollback error = %v, want %v", err, rollbackCause)
	}

	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM records`).Scan(&count); err != nil {
		t.Fatalf("count transaction records: %v", err)
	}
	if count != 1 {
		t.Fatalf("record count = %d, want only committed row", count)
	}

	if err := runtime.InTransaction(context.Background(), nil); err == nil {
		t.Fatal("nil transaction work succeeded")
	}
}

// NFR-DATABASE-004
func TestDatabaseRuntimeHonorsBusyTimeoutUnderWriterContention(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "contention.db")
	first := openDatabaseRuntimeAtPath(t, databasePath, 50*time.Millisecond)
	second := openDatabaseRuntimeAtPath(t, databasePath, 50*time.Millisecond)

	if _, err := first.SQLDB().Exec(`CREATE TABLE records (value TEXT NOT NULL)`); err != nil {
		t.Fatalf("create contention fixture: %v", err)
	}

	release := make(chan struct{})
	writerReady := make(chan error, 1)
	writerDone := make(chan error, 1)
	go func() {
		err := first.InTransaction(context.Background(), func(transaction platformdatabase.DBTX) error {
			if _, err := transaction.ExecContext(
				context.Background(),
				`INSERT INTO records (value) VALUES ('first')`,
			); err != nil {
				return err
			}
			writerReady <- nil
			<-release
			return nil
		})
		if err != nil {
			select {
			case writerReady <- err:
			default:
			}
		}
		writerDone <- err
	}()

	if err := <-writerReady; err != nil {
		t.Fatalf("start first writer transaction: %v", err)
	}
	err := second.InTransaction(context.Background(), func(transaction platformdatabase.DBTX) error {
		_, err := transaction.ExecContext(
			context.Background(),
			`INSERT INTO records (value) VALUES ('second')`,
		)
		return err
	})
	close(release)
	if writerErr := <-writerDone; writerErr != nil {
		t.Fatalf("first writer transaction: %v", writerErr)
	}
	if err == nil {
		t.Fatal("competing writer succeeded while write lock was held")
	}
}

// NFR-DATABASE-005
func TestDatabaseRuntimeHealthAndGracefulClose(t *testing.T) {
	runtime := openDatabaseRuntime(t, "health.db", platformdatabase.DefaultBusyTimeout)

	if err := runtime.Health(context.Background()); err != nil {
		t.Fatalf("health check before close: %v", err)
	}
	if err := runtime.Close(); err != nil {
		t.Fatalf("first close: %v", err)
	}
	if err := runtime.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
	if err := runtime.Health(context.Background()); err == nil {
		t.Fatal("health check after close succeeded")
	}
}

func openDatabaseRuntime(t *testing.T, name string, busyTimeout time.Duration) *platformdatabase.Runtime {
	t.Helper()
	return openDatabaseRuntimeAtPath(t, filepath.Join(t.TempDir(), name), busyTimeout)
}

func openDatabaseRuntimeAtPath(
	t *testing.T,
	path string,
	busyTimeout time.Duration,
) *platformdatabase.Runtime {
	t.Helper()

	options := platformdatabase.DefaultOptions(path)
	options.BusyTimeout = busyTimeout
	runtime, err := platformdatabase.Open(context.Background(), options)
	if err != nil {
		t.Fatalf("open database runtime: %v", err)
	}
	t.Cleanup(func() {
		if err := runtime.Close(); err != nil {
			t.Errorf("close database runtime: %v", err)
		}
	})
	return runtime
}
