package database

import (
	"context"
	"database/sql"
)

// DBTX is the database contract shared by a pool and an active transaction.
// It matches the contract consumed by generated sqlc query packages.
type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	PrepareContext(context.Context, string) (*sql.Stmt, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// TransactionWork is application work executed against one database transaction.
type TransactionWork func(DBTX) error

// TransactionRunner is the injectable application transaction boundary.
type TransactionRunner interface {
	InTransaction(context.Context, TransactionWork) error
}

var _ TransactionRunner = (*Runtime)(nil)
