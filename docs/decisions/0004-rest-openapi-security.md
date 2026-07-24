# ADR-0004: REST/OpenAPI, authentication và concurrency contract

- **Status:** Accepted
- **Date:** 2026-07-23

## Context

Frontend React và các integration tương lai cần contract ổn định. Staff và candidate có trust model khác nhau; resource có concurrent edits và tenant isolation là yêu cầu bắt buộc.

## Decision

- REST JSON dưới server base `/api/v1`, contract-first bằng OpenAPI 3.1.
- JSON dùng `snake_case`; timestamp RFC 3339 UTC; public ID là UUID/ULID string.
- Staff authentication dùng opaque session cookie HttpOnly/Secure/SameSite; mutation bắt buộc CSRF header/token.
- Candidate dùng bearer magic token một lần/giới hạn purpose, lưu hash server-side; không tái sử dụng staff session.
- Tenant được resolve từ staff session/current membership hoặc resource của magic token, không tin `tenant_id` từ client payload.
- Authorization deny-by-default tại service/policy layer và repository query tenant-scoped.
- Update resource có nguy cơ xung đột dùng integer `version`; stale update trả `409 version_conflict`.
- Error envelope thống nhất: `code`, `message`, `details`, `request_id`.
- Resource ngoài scope/tenant trả `404` để không leak existence; resource trong scope nhưng action bị cấm trả `403`.
- List endpoint có pagination/filter/sort whitelist; không trả collection không giới hạn.

## Consequences

- Có thể generate types/client và kiểm tra breaking change trong CI.
- Cookie + CSRF đòi hỏi browser/API coordination.
- Magic token endpoint phải có security scheme/purpose riêng.
- OpenAPI phải được cập nhật cùng feature, không viết sau khi code hoàn tất.

## Alternatives rejected

- JWT staff tự chứa quyền: revoke/deactivate và tenant switch phức tạp hơn opaque session.
- GraphQL cho MVP: tăng authorization/query complexity khi use case chủ yếu CRUD/workflow.
- Last-write-wins: không chấp nhận cho pipeline, settings, scorecard và versioned content.
