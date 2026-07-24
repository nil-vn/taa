# Persistence conventions

This document applies the accepted common-data rules from `spec.md`,
ADR-0002 and ADR-0004. Domain migrations may add stricter constraints but must
not weaken these defaults.

## Public identifiers and time

- Generate opaque public IDs through `idgen.IDGenerator`. The production
  implementation emits UUIDv4 strings; repositories store them as `TEXT` and
  never expose SQLite row IDs.
- Obtain application time through `clock.Clock`, once per logical mutation.
- Normalize persisted timestamps to UTC. API transports format them as RFC 3339.

## Mutable record fields

Every mutable domain record uses these canonical columns unless its owning WBS
documents why a field is not applicable:

```sql
created_at TEXT NOT NULL,
updated_at TEXT NOT NULL,
deleted_at TEXT NULL,
version INTEGER NOT NULL DEFAULT 1 CHECK (version >= 1)
```

- Insert sets `created_at` and `updated_at` to the same injected-clock value,
  leaves `deleted_at` null and starts `version` at `1`.
- Successful updates preserve `created_at`, set `updated_at` to the mutation
  time and increment `version` exactly once.
- Soft delete is a versioned mutation: set both `deleted_at` and `updated_at`
  to the same UTC value and increment `version`. Default queries exclude rows
  whose `deleted_at` is not null.
- Domain archive/status remains separate from `deleted_at`.

## Optimistic update pattern

Repositories scope tenant and resource before mutation and include the expected
positive version in the update predicate:

```sql
UPDATE resource
SET value = ?, updated_at = ?, version = version + 1
WHERE tenant_id = ?
  AND id = ?
  AND version = ?
  AND deleted_at IS NULL;
```

One affected row means success. Zero affected rows requires a tenant-scoped
existence/version check in the repository or service boundary: an absent or
out-of-scope resource maps to `resource_not_found`; a stale in-scope resource
maps to `version_conflict`. Never load a record globally before making this
decision.

Application services depend on `database.TransactionRunner`; callbacks receive
the `database.DBTX` contract shared by `*sql.DB`, `*sql.Tx` and generated sqlc
queries. Keep transaction callbacks short for the SQLite single-writer model.
