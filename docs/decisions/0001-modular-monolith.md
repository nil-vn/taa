# ADR-0001: Modular monolith theo domain module

- **Status:** Accepted
- **Date:** 2026-07-23
- **Deciders:** Product/Engineering

## Context

MVP có nhiều domain liên quan chặt chẽ, cần transaction nhất quán và sẽ chạy trên một VPS. Microservice làm tăng deployment, tracing, consistency và operational cost khi chưa có nhu cầu scale độc lập đã chứng minh.

## Decision

- Dùng một Go codebase và một deployable application theo kiến trúc modular monolith.
- Tách module: Identity, Tenant, Client, Recruitment, Assessment, Interview, Notification, FileAsset, AI, Search, Reporting và Audit.
- API và worker có thể dùng cùng module/binary source nhưng chạy qua entrypoint/mode riêng.
- Domain/service chứa quy tắc; transport chỉ map request/response; repository cô lập persistence.
- Module giao tiếp qua service interface hoặc internal event, không truy cập trực tiếp bảng/repository riêng của module khác nếu chưa có contract.
- Transaction cross-module được điều phối ở application service rõ ràng.

## Consequences

### Positive

- Deploy, local development và transaction đơn giản.
- Module boundary vẫn cho phép tách service sau này.
- Phù hợp SQLite single-writer và đội ngũ MVP.

### Negative

- Không scale/deploy từng module độc lập.
- Boundary chỉ được bảo vệ bởi package design, review và test.
- Một lỗi process có thể ảnh hưởng toàn application; worker mode cần giới hạn concurrency và graceful shutdown.

## Revisit triggers

- Một module cần scale/deploy độc lập vì tải hoặc SLA khác biệt.
- Team ownership tách biệt và release cadence gây cản trở rõ ràng.
- External integration yêu cầu isolation hoặc security boundary riêng.

Khi tách, ưu tiên module có adapter/event contract ổn định; không chia service chỉ theo bảng dữ liệu.
