# Database workflow

- Versioned SQL migrations live in `db/migrations/` and are managed with `go tool goose`.
- The migration files are embedded into `cmd/admin`; run `admin migrate` before
  application startup and `admin migrate status` to inspect them.
- Named SQL queries live in `db/queries/` and are generated with `go tool sqlc generate -f db/sqlc.yaml`.
- Generated query code is written to `internal/platform/database/sqlcgen/`.

Production migrations are forward-only. See
`docs/operations/database-migrations.md` before planning any incompatible
schema change.
