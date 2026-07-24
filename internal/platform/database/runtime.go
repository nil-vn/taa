package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultBusyTimeout bounds how long SQLite waits for a competing writer.
	DefaultBusyTimeout = 5 * time.Second

	singleWriterMaxOpenConnections = 1
	singleWriterMaxIdleConnections = 1
)

// Options configures the SQLite runtime.
type Options struct {
	Path               string
	BusyTimeout        time.Duration
	MaxOpenConnections int
	MaxIdleConnections int
}

// DefaultOptions returns the production-safe SQLite defaults for a database path.
func DefaultOptions(path string) Options {
	return Options{
		Path:               path,
		BusyTimeout:        DefaultBusyTimeout,
		MaxOpenConnections: singleWriterMaxOpenConnections,
		MaxIdleConnections: singleWriterMaxIdleConnections,
	}
}

// Runtime owns the SQLite connection pool and transaction boundary.
type Runtime struct {
	database *sql.DB

	closeOnce sync.Once
	closeErr  error
}

// Open creates and verifies a SQLite runtime configured for the MVP single-writer model.
func Open(ctx context.Context, options Options) (*Runtime, error) {
	dsn, err := dataSourceName(options)
	if err != nil {
		return nil, err
	}

	database, err := sql.Open(DriverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}
	database.SetMaxOpenConns(options.MaxOpenConnections)
	database.SetMaxIdleConns(options.MaxIdleConnections)

	runtime := &Runtime{database: database}
	if err := runtime.verify(ctx, options.BusyTimeout); err != nil {
		_ = runtime.Close()
		return nil, err
	}

	return runtime, nil
}

// SQLDB exposes the managed pool to repository and generated query packages.
func (runtime *Runtime) SQLDB() *sql.DB {
	return runtime.database
}

// Health verifies that SQLite can acquire a connection and execute a query.
func (runtime *Runtime) Health(ctx context.Context) error {
	if err := runtime.database.PingContext(ctx); err != nil {
		return fmt.Errorf("ping sqlite database: %w", err)
	}

	var value int
	if err := runtime.database.QueryRowContext(ctx, "SELECT 1").Scan(&value); err != nil {
		return fmt.Errorf("query sqlite database: %w", err)
	}
	if value != 1 {
		return fmt.Errorf("query sqlite database: unexpected health value %d", value)
	}

	return nil
}

// InTransaction runs work in a short transaction, committing only on success.
func (runtime *Runtime) InTransaction(ctx context.Context, work func(*sql.Tx) error) (err error) {
	if work == nil {
		return errors.New("database transaction work is required")
	}

	transaction, err := runtime.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin database transaction: %w", err)
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			_ = transaction.Rollback()
			panic(recovered)
		}
	}()

	if err := work(transaction); err != nil {
		if rollbackErr := transaction.Rollback(); rollbackErr != nil {
			return errors.Join(err, fmt.Errorf("rollback database transaction: %w", rollbackErr))
		}
		return err
	}

	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit database transaction: %w", err)
	}
	return nil
}

// Close releases the SQLite pool. It is safe to call more than once.
func (runtime *Runtime) Close() error {
	runtime.closeOnce.Do(func() {
		runtime.closeErr = runtime.database.Close()
	})
	if runtime.closeErr != nil {
		return fmt.Errorf("close sqlite database: %w", runtime.closeErr)
	}
	return nil
}

func dataSourceName(options Options) (string, error) {
	if strings.TrimSpace(options.Path) == "" {
		return "", errors.New("sqlite database path is required")
	}
	if options.BusyTimeout < time.Millisecond {
		return "", errors.New("sqlite busy timeout must be at least 1ms")
	}
	if options.MaxOpenConnections != singleWriterMaxOpenConnections {
		return "", fmt.Errorf(
			"sqlite max open connections must be %d for the single-writer runtime",
			singleWriterMaxOpenConnections,
		)
	}
	if options.MaxIdleConnections < 0 || options.MaxIdleConnections > options.MaxOpenConnections {
		return "", errors.New("sqlite max idle connections must be between zero and max open connections")
	}

	absolutePath, err := filepath.Abs(options.Path)
	if err != nil {
		return "", fmt.Errorf("resolve sqlite database path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o700); err != nil {
		return "", fmt.Errorf("create sqlite database directory: %w", err)
	}

	dsn := url.URL{Scheme: "file", Path: filepath.ToSlash(absolutePath)}
	query := dsn.Query()
	query.Add("_pragma", "journal_mode(WAL)")
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", options.BusyTimeout.Milliseconds()))
	dsn.RawQuery = query.Encode()

	return dsn.String(), nil
}

func (runtime *Runtime) verify(ctx context.Context, busyTimeout time.Duration) error {
	if err := runtime.Health(ctx); err != nil {
		return err
	}

	var journalMode string
	if err := runtime.database.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil {
		return fmt.Errorf("read sqlite journal mode: %w", err)
	}
	if !strings.EqualFold(journalMode, "wal") {
		return fmt.Errorf("sqlite journal mode is %q, want WAL", journalMode)
	}

	var foreignKeys int
	if err := runtime.database.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		return fmt.Errorf("read sqlite foreign key setting: %w", err)
	}
	if foreignKeys != 1 {
		return fmt.Errorf("sqlite foreign keys are disabled")
	}

	var actualBusyTimeout int64
	if err := runtime.database.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&actualBusyTimeout); err != nil {
		return fmt.Errorf("read sqlite busy timeout: %w", err)
	}
	if actualBusyTimeout != busyTimeout.Milliseconds() {
		return fmt.Errorf(
			"sqlite busy timeout is %dms, want %dms",
			actualBusyTimeout,
			busyTimeout.Milliseconds(),
		)
	}

	return nil
}
