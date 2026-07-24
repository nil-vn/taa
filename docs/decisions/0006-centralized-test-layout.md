# ADR-0006: Centralized test layout dưới `tests/`

- **Status:** Accepted
- **Date:** 2026-07-23

## Context

Yêu cầu dự án là tách toàn bộ test case khỏi production logic để source module dễ đọc. Go và frontend thường colocate tests, nhưng project chấp nhận black-box testing qua exported contract.

## Decision

- Toàn bộ test case nằm dưới một root `tests/`; không đặt `*_test.go` cạnh Go production package và không đặt `*.test.ts(x)`/`*.spec.ts(x)` trong `web/src`.
- Phân suite: backend unit/integration, frontend unit/component, E2E, security, performance, fixtures, helpers và config.
- Backend tests import module qua public/package API; không export internals chỉ để test.
- Clock, ID và external providers được inject; fakes/factories/harness chỉ nằm dưới `tests/helpers`.
- Vitest/Playwright/Go commands được cấu hình chạy test ở root này; CI có lệnh riêng từng suite và `make test-all`.
- Mọi test gắn FR/NFR ID để duy trì traceability.

## Consequences

### Positive

- Production directories không lẫn testcase/fixture/mock.
- Security/integration/E2E assets được quản lý thống nhất.
- Khuyến khích test behavior qua contract.

### Negative

- Go black-box tests không truy cập unexported symbol; pure internal helper cần được kiểm chứng gián tiếp hoặc refactor thành domain API có ý nghĩa.
- Import path/test config phức tạp hơn convention mặc định.
- Frontend component test cách xa component source, cần naming/path discipline.

## Guardrails

- CI fail nếu phát hiện test pattern ngoài `tests/`.
- Không tạo production endpoint chỉ để seed test; seed dùng `cmd/admin` hoặc test harness không build vào production image.
- Test helper không được import bởi production code.
