# Database workflow

- Versioned SQL migrations live in `db/migrations/` and are managed with `go tool goose`.
- Named SQL queries live in `db/queries/` and are generated with `go tool sqlc generate -f db/sqlc.yaml`.
- Generated query code is written to `internal/platform/database/sqlcgen/`.

The first schema and migration runner are introduced by WBS-02.03. WBS-01.01 only pins the tools and establishes their paths.
