# Database migration runbook

## Policy

Production migrations are versioned, immutable and forward-only. Create a new
migration to correct an applied migration; never edit, delete, renumber or run a
`down` migration against a shared database.

Run migrations as a separate administration step before starting the new API
or worker image. Only one migration process may run, and application writers
must be stopped for a migration that cannot remain compatible with the
currently deployed image.

Prefer expand-and-contract changes:

1. Add nullable columns, new tables or compatible indexes.
2. Deploy code that can read both old and new representations.
3. Backfill in bounded, restartable batches outside a long migration
   transaction.
4. Enforce new constraints or remove old data only in a later deployment after
   compatibility has been verified.

## Normal deployment

From a configured native checkout:

```bash
make migrate-status
make migrate
make migrate-status
make dev-api
```

For the Compose deployment, run the embedded administration binary against the
same persistent volume before starting the API. The normal local workflow
encodes this dependency:

```bash
make compose-up
docker compose ps --all
```

The one-shot `migrate` service runs `/app/admin migrate` and must exit `0`
before Compose starts `api`; both services inherit the same database path and
mount the same `app_data` volume. If migration exits non-zero, Compose does not
start the API. For an explicit pre-deployment status sequence:

```bash
docker compose run --rm --entrypoint /app/admin migrate migrate status
docker compose run --rm migrate
docker compose run --rm --entrypoint /app/admin migrate migrate status
docker compose up -d api web
```

Verify that the reported current version matches the highest migration in
`db/migrations/`, then verify `/api/v1/health/ready`. Readiness returns `503`
when the migration table is missing, behind, ahead or malformed; the API never
applies or repairs migrations itself.

## Gate for an incompatible migration

An incompatible migration must not be merged or deployed until its change
includes all of the following:

- an identified last compatible application image and schema version;
- a maintenance window with every application writer stopped;
- a consistent SQLite online backup stored outside the VPS, plus a manifest
  containing UTC timestamp, source schema version, image identifier, byte size
  and SHA-256 checksum;
- a successful integrity check and restore rehearsal of that backup;
- explicit validation queries, expected duration, disk-space requirement and
  abort conditions;
- a recovery decision between a compatible forward fix and full database
  restore, including the effect on the 24-hour RPO and 4-hour RTO.

Do not use a plain copy of an active SQLite database file because committed WAL
content may be omitted. Use the platform snapshot facility or SQLite's online
backup command. One example, executed by an operator on the database host, is:

```bash
sqlite3 "$APP_DB_PATH" ".timeout 5000" ".backup '$BACKUP_PATH'"
sqlite3 "$BACKUP_PATH" "PRAGMA integrity_check;"
sha256sum "$BACKUP_PATH"
```

Record the command output in the deployment change and transfer the backup and
manifest to storage separate from the production VPS before migration.

## Recovery after a failed incompatible migration

1. Keep all application writers stopped and capture migration logs without
   secrets or candidate data.
2. If the schema remains compatible, deploy a reviewed forward-fix migration.
3. Otherwise archive the failed database together with its `-wal` and `-shm`
   files for investigation, restore the verified backup to the configured
   database path and restore its ownership/permissions.
4. Run `PRAGMA integrity_check;`, then `admin migrate status`.
5. Start only the last image compatible with the restored schema and verify
   readiness plus critical read/write smoke tests.
6. Record actual data-loss window and recovery duration against RPO/RTO before
   resuming normal traffic.
