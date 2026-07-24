# ADR-0008: Allowlisted audit changes

- **Status:** Accepted
- **Date:** 2026-07-24

## Context

Audit Event phải hỗ trợ điều tra bảo mật nhưng không được trở thành kho chứa
secret hoặc PII không cần thiết. Contract `Changes map[string]any` cho phép
caller gửi mọi JSON shape. Redaction theo tên key không bảo vệ được email,
token, CV, assessment answer, AI context, raw search query hoặc file binary khi
chúng nằm dưới key chung như `before`, `after`, `value`, `payload`, trong list,
hoặc dưới naming variant chưa biết.

## Decision

- Audit Event chỉ nhận opaque `audit.Changes`; không nhận raw map, slice,
  scalar hoặc JSON từ caller.
- `audit.Changes` được tạo qua validated constructor với hai representation:
  - state transition cho field được allowlist, có đúng `before`/`after` là
    canonical identifier;
  - `changed_fields`, chỉ chứa tên field allowlist và không chứa giá trị.
- Sensitive field có thể được ghi nhận là đã thay đổi qua `changed_fields`,
  nhưng raw value không có representation trong contract.
- Unknown field, generic key, naming variant, nested shape, non-string state,
  invalid identifier, duplicate field hoặc metadata vượt 4 KiB bị từ chối
  trước persistence.
- Empty changes vẫn hợp lệ và được lưu thành `{}`.

## Consequences

### Positive

- Raw PII/secret không thể đi tới audit writer qua supported application API.
- Audit vẫn giữ action/resource và canonical state transition hữu ích, đồng
  thời ghi nhận được field nhạy cảm đã đổi mà không lưu giá trị.
- Validation và size bound không phụ thuộc heuristic nhận diện nội dung.

### Negative

- Mỗi loại metadata mới cần review và bổ sung allowlist.
- Audit không lưu arbitrary diagnostic payload; timeline nghiệp vụ hoặc domain
  event phải sở hữu dữ liệu chi tiết cần thiết.

## Guardrails

- Không thêm constructor nhận `any`, raw JSON hoặc arbitrary map mà không áp
  dụng exact allowlist/shape validation.
- Error validation không được include raw metadata value.
- Security tests phải bao phủ generic keys, camelCase/naming variants, nested
  map/list, mọi nhóm dữ liệu cấm và size limit.
- Audit transaction, append-only constraint và sensitive-field marker phải
  tiếp tục được kiểm chứng.
