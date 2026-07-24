# Architecture Decision Records

| ADR | Quyết định | Status |
|---|---|---|
| [ADR-0001](0001-modular-monolith.md) | Modular monolith theo domain module | Accepted |
| [ADR-0002](0002-sqlite-persistence.md) | SQLite WAL cho MVP và trigger migration | Accepted |
| [ADR-0003](0003-database-outbox-jobs.md) | Database-backed outbox/job queue | Accepted |
| [ADR-0004](0004-rest-openapi-security.md) | REST/OpenAPI, auth và optimistic concurrency | Accepted |
| [ADR-0005](0005-storage-provider-adapters.md) | S3-compatible storage và provider adapters | Accepted |
| [ADR-0006](0006-centralized-test-layout.md) | Toàn bộ test dưới một `tests/` root | Accepted |
| [ADR-0007](0007-immutable-non-staff-authorization-scope.md) | Immutable candidate/system/public authorization scope và anonymous audit identity | Accepted |
| [ADR-0008](0008-allowlisted-audit-changes.md) | Opaque, allowlisted và size-bounded audit changes | Accepted |

Quy ước status: `Proposed`, `Accepted`, `Superseded`, `Deprecated`. ADR đã Accepted không bị sửa để thay đổi quyết định; tạo ADR mới và liên kết `Supersedes`.
