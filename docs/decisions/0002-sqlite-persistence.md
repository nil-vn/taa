# ADR-0002: SQLite WAL làm persistence cho MVP

- **Status:** Accepted
- **Date:** 2026-07-23

## Context

MVP triển khai trên một VPS, cần vận hành đơn giản và chưa có bằng chứng về multi-writer/horizontal scale. Spec yêu cầu có đường chuyển sang Turso/libSQL hoặc cloud database.

## Decision

- Dùng SQLite3 với foreign keys, WAL, busy timeout và transaction ngắn.
- Chỉ một application deployment được phép ghi; API/worker phải phối hợp connection/concurrency để tránh writer contention.
- Truy cập bằng `database/sql` + `sqlc`; migration có version và chạy tách trước application startup.
- Mọi bảng tenant-scoped có `tenant_id`; foreign key/unique index bao gồm tenant khi cần.
- Public identifier là UUID/ULID string; không expose SQLite rowid.
- Repository không dựa vào SQLite-only behavior nếu có cách SQL portable hợp lý.
- Production backup phải dùng cơ chế consistent snapshot/online backup phù hợp và đi kèm file manifest.

## Consequences

### Positive

- Ít hạ tầng, backup/local setup đơn giản.
- ACID transaction phù hợp modular monolith.
- Hiệu năng đủ tốt cho quy mô MVP đọc nhiều/ghi vừa phải.

### Negative

- Single writer và một application replica ghi.
- Long transaction/report có thể gây contention.
- Một số schema/query cần sửa khi chuyển PostgreSQL.

## Migration triggers

Đánh giá chuyển database khi một trong các điều kiện lặp lại sau khi đã tối ưu query/index/transaction:

- Cần nhiều API/worker replica cùng ghi hoặc zero-downtime writer failover.
- `SQLITE_BUSY`/write queue ảnh hưởng SLO ở tải production.
- Database hoặc report vượt khả năng backup/restore trong RPO/RTO.
- Cần distributed read gần người dùng: ưu tiên đánh giá Turso/libSQL.
- Cần multi-writer, transaction/concurrency/reporting phức tạp: ưu tiên PostgreSQL.

Migration chỉ bắt đầu sau khi có compatibility audit cho types, SQL functions, FTS, upsert và locking semantics.
