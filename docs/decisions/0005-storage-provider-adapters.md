# ADR-0005: S3-compatible storage và external provider adapters

- **Status:** Accepted
- **Date:** 2026-07-23

## Context

Ứng dụng xử lý CV/file nhạy cảm và tích hợp SMTP, AI, malware scanning. MVP cần chạy local/VPS nhưng không được khóa vào một nhà cung cấp.

## Decision

- Định nghĩa interface tại boundary: `ObjectStorage`, `MailProvider`, `AIProvider`, `MalwareScanner`.
- Object storage contract hỗ trợ upload stream, download stream, delete và signed URL ngắn hạn.
- Local development dùng filesystem implementation; production dùng S3-compatible implementation (MinIO hoặc cloud object storage).
- Storage key là opaque và tenant/resource scoped; không chứa filename/email/PII.
- File mới ở quarantine, MIME/size/checksum được xác minh và chỉ downloadable sau trạng thái `clean`.
- SMTP và một OpenAI-compatible AI provider là implementation MVP; provider metadata/failure được chuẩn hóa.
- Test dùng fake adapters trong `tests/helpers`; không gọi network/provider thật.

## Consequences

- Có thể đổi provider và test failure mode dễ dàng.
- Interface phải giữ ở capability chung, không leak SDK-specific type.
- Signed URL/object lifecycle giữa filesystem và S3 cần behavior parity tests.

## Revisit triggers

- Provider mới cần capability không thể biểu diễn an toàn bằng interface hiện tại.
- Compliance yêu cầu customer-managed key, regional storage hoặc antivirus service riêng.
- Video/transcription được đưa vào scope; tạo adapter/ADR riêng, không nhồi vào FileAsset/AI hiện tại.
