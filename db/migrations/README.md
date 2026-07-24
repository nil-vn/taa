# Migrations

Versioned Goose SQL migrations live in this directory and are embedded in the
administration binary.

- Name files `<zero-padded numeric version>_<snake_case_name>.sql`.
- Add forward-only migrations; never edit or remove a migration already applied
  to any shared environment.
- Keep each migration transactional and short enough for the SQLite
  single-writer deployment.
- Run migrations separately before application startup with
  `admin migrate`; inspect state with `admin migrate status`.
- Do not add a production `down` command. Use a compatible follow-up migration,
  or the reviewed backup/restore procedure for a breaking migration.

See `docs/operations/database-migrations.md` for deployment and recovery steps.
