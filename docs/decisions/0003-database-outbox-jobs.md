# ADR-0003: Database-backed outbox và job queue

- **Status:** Accepted
- **Date:** 2026-07-23

## Context

Email, AI, file processing, export và retention cần chạy nền. MVP không cần Redis/message broker nhưng phải tránh mất event giữa commit nghiệp vụ và enqueue.

## Decision

- Lưu outbox/job trong SQLite; tạo nghiệp vụ và enqueue event/job trong cùng transaction.
- Job chứa type, versioned payload, tenant/resource reference, status, attempt count, schedule, lease, idempotency key và last error đã redact.
- Worker claim bằng transaction/lease, retry exponential backoff có jitter và chuyển `dead_letter` sau giới hạn.
- Handler phải idempotent; external side effect dùng idempotency key/delivery record khi provider hỗ trợ.
- Job payload không chứa binary, secret, raw magic token hoặc PII không cần thiết; worker tải resource lại và authorize system scope từ DB.
- API và worker có thể chạy process riêng từ cùng codebase.

## Consequences

- Không cần vận hành broker riêng; consistency nghiệp vụ/outbox rõ ràng.
- Throughput bị giới hạn bởi SQLite writer và polling.
- Cần lease recovery, cleanup và dead-letter runbook.

## Revisit triggers

- Queue latency/throughput không đạt SLO sau batching/index/concurrency tuning.
- Cần delayed scheduling hoặc fan-out ở quy mô lớn.
- Cần worker độc lập theo vùng hoặc provider.

Khi thay queue, giữ nguyên typed handler contract và outbox semantics để migration không làm mất event.
