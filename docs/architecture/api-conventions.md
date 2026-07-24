# API Conventions

**Status:** Accepted for `/api/v1`  
**Contract:** `api/openapi.yaml`  
**Last updated:** 2026-07-23

## 1. Resource và naming

- REST JSON; collection path dùng plural kebab-case, JSON field dùng `snake_case`.
- Server base `/api/v1`; version không lặp lại trong từng path.
- Public ID là UUID/ULID string; không expose DB integer.
- Timestamp là RFC 3339 UTC; date-only dùng `YYYY-MM-DD` khi domain thực sự không có time.
- Enum dùng lowercase `snake_case` theo `domain-glossary.md`.
- `tenant_id` không nhận từ payload của tenant-scoped request; server resolve từ actor context.

## 2. Authentication và CSRF

- Staff: opaque cookie `session`; mutation gửi `X-CSRF-Token`.
- Candidate: `Authorization: Bearer <magic-token>`; token đúng purpose và resource.
- Public/health endpoint khai báo `security: []` rõ ràng.
- Endpoint hỗ trợ nhiều actor phải khai báo security alternative và mô tả projection dữ liệu cho từng actor.

## 3. HTTP method/status

| Action | Method | Success |
|---|---|---|
| List/read | `GET` | `200` |
| Create sync | `POST` | `201` + `Location` khi có resource URL |
| Action/state transition | `POST /resource/{id}/{action}` | `200` hoặc `202` nếu async |
| Full replace settings | `PUT` | `200` |
| Partial update resource | `PATCH` | `200` |
| Delete/no body | `DELETE` | `204` |
| Async export/AI/file processing | `POST` | `202` + job/artifact resource |

Không dùng `200` với error nằm trong response body.

## 4. Error envelope

```json
{
  "code": "version_conflict",
  "message": "Resource was modified by another request.",
  "details": [
    {"field": "version", "code": "stale", "message": "Reload and retry."}
  ],
  "request_id": "01J..."
}
```

| HTTP | Khi dùng | Code ví dụ |
|---|---|---|
| `400` | JSON/query malformed | `invalid_request` |
| `401` | Chưa/sai authentication | `authentication_required`, `invalid_token` |
| `403` | Resource trong scope nhưng action bị cấm | `forbidden` |
| `404` | Không tồn tại hoặc nằm ngoài tenant/scope | `resource_not_found` |
| `409` | Version/state/unique conflict | `version_conflict`, `invalid_state`, `already_exists` |
| `413` | Upload/body quá giới hạn | `payload_too_large` |
| `415` | Media type không hỗ trợ | `unsupported_media_type` |
| `422` | Field/domain validation | `validation_failed` |
| `429` | Rate limit | `rate_limited` |
| `500` | Lỗi không dự kiến, đã redact | `internal_error` |
| `503` | Dependency/readiness tạm thời | `service_unavailable` |

`message` an toàn cho người dùng; `details` không chứa SQL/stack/secret/PII. Mọi error có `request_id` giống response header `X-Request-ID`.

## 5. Pagination, filter và sort

- Dùng cursor pagination cho collection có thay đổi thường xuyên; MVP có thể dùng page pagination cho report aggregate nhưng phải khai báo riêng.
- Query chuẩn: `limit` mặc định 25, tối đa 100; `cursor` opaque.
- Response collection:

```json
{
  "items": [],
  "page": {
    "next_cursor": null,
    "has_more": false
  }
}
```

- Filter/sort field dùng allowlist trong OpenAPI; sort format `field` hoặc `-field`.
- Search query `q` dài 2–100 ký tự sau trim; không ghi raw query vào log.

## 6. Optimistic concurrency và idempotency

- Mutable resource có `version >= 1`.
- `PATCH`/`PUT` gửi `version` trong body; action transition gửi version cùng command.
- Stale version trả `409 version_conflict`, kèm current version nếu không làm lộ dữ liệu.
- Create/action có nguy cơ retry gây side effect hỗ trợ `Idempotency-Key`; server scope key theo tenant + actor + operation và lưu kết quả trong cửa sổ cấu hình.
- Async job/provider side effect luôn có internal idempotency key.

## 7. Validation và redaction

- Parse/shape validation tại transport; business validation tại service/domain.
- Unknown JSON field bị từ chối cho mutation để phát hiện client contract drift.
- Body/query/upload có giới hạn trước khi parse toàn bộ.
- Không log password, cookie, CSRF, bearer token, raw search query, CV, assessment answer hoặc AI context.

## 8. Caching và file

- Authenticated/PII response mặc định `Cache-Control: no-store`.
- Public job có thể cache ngắn và phải invalidated khi pause/close/update published version.
- File riêng tư được stream qua authorized endpoint hoặc signed URL ngắn hạn; dùng safe `Content-Disposition` và `X-Content-Type-Options: nosniff`.

## 9. Contract change

- Additive optional field là non-breaking.
- Xóa/đổi tên field, đổi enum semantics, tăng required fields hoặc đổi security là breaking.
- Breaking change cần API version/transition plan và cập nhật OpenAPI, traceability, frontend client và tests trong cùng work package.
