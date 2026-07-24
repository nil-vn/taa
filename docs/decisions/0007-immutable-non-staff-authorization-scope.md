# ADR-0007: Immutable non-staff authorization scope

- **Status:** Accepted
- **Date:** 2026-07-24
- **Extends:** ADR-0004

## Context

ADR-0004 yêu cầu candidate magic token giới hạn purpose và authorization
deny-by-default, nhưng chưa khóa nơi lưu scope. ActorContext chỉ chứa actor ID
và tenant cho candidate/system sẽ cho phép service vô tình authorize resource
hoặc operation không thuộc token/job. Anonymous public flow cũng là một actor
theo glossary nhưng chưa có representation nhất quán trong policy và audit.

## Decision

- `ActorContext` là contract bắt buộc chứa authorization scope bất biến do
  server resolve cho mọi non-staff actor.
- Candidate scope gồm magic-link purpose và resource binding đã xác minh.
- System scope gồm operation và tenant/resource binding từ job payload đã được
  đối chiếu database.
- Anonymous scope gồm public action và published job binding do public
  resolver tạo; request payload không được mở rộng scope này.
- Policy đối chiếu tenant/resource trước action. Tenant hoặc resource ngoài
  scope trả `404 resource_not_found`; resource trong scope nhưng purpose,
  operation hoặc public action không khớp trả `403 forbidden`.
- Candidate/system có actor ID đã xác minh. Anonymous không có identity; audit
  lưu `actor_type=anonymous`, `actor_id=NULL`. Không dùng sentinel ID.

## Consequences

### Positive

- Service không thể nhận một candidate/system/public actor hợp lệ nhưng thiếu
  scope.
- Candidate purpose, worker operation và public action dùng chung quy tắc
  chống existence disclosure.
- Audit phân biệt rõ anonymous với một actor có danh tính.

### Negative

- Resolver của từng domain phải tạo đúng typed scope trước khi gọi service.
- Audit schema cần forward migration để hỗ trợ nullable actor ID có điều kiện.

## Guardrails

- Không cung cấp constructor non-staff chỉ nhận actor ID/tenant.
- Scope field là private và chỉ được tạo qua validated constructor.
- Security suite phải có negative matrix cho sai tenant, resource và
  purpose/operation/action.
- Domain repository vẫn phải tenant/resource-scope query trước policy action;
  ActorContext không thay thế query isolation.
