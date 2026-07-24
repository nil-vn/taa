# Recruitment Automation MVP — Implementation Plan & WBS

## 1. Mục tiêu và cách sử dụng kế hoạch

Tài liệu này phân rã công việc triển khai MVP từ `spec.md` theo đúng thứ tự phụ thuộc. Mỗi work package có đầu ra, task cụ thể và điều kiện hoàn thành để một kỹ sư/agent có thể bắt đầu implement mà không phải tự quyết định lại kiến trúc.

Quy tắc thực thi:

- Thực hiện tuần tự theo WBS từ WP-00 đến WP-16; chỉ song song các task được ghi rõ không phụ thuộc nhau.
- Mỗi thay đổi database phải đi kèm migration, query, API contract và test tương ứng.
- Mỗi endpoint phải có authentication/authorization, tenant scoping, validation, error contract, audit requirement và test trước khi được xem là hoàn thành.
- Không merge tính năng nếu test bắt buộc của work package chưa chạy qua.
- AI, email, storage và malware scanning luôn đi qua adapter; test không gọi dịch vụ thật.
- Không triển khai các hạng mục được đánh dấu ngoài phạm vi MVP trong `spec.md`.

## 2. Cấu trúc repository mục tiêu

```text
.
├── api/
│   └── openapi.yaml
├── cmd/
│   ├── api/
│   ├── worker/
│   └── admin/
├── internal/
│   ├── platform/
│   │   ├── auth/
│   │   ├── config/
│   │   ├── database/
│   │   ├── httpx/
│   │   ├── jobs/
│   │   ├── logging/
│   │   └── observability/
│   ├── identity/
│   ├── tenant/
│   ├── client/
│   ├── recruitment/
│   ├── assessment/
│   ├── interview/
│   ├── notification/
│   ├── fileasset/
│   ├── ai/
│   ├── search/
│   ├── reporting/
│   └── audit/
├── db/
│   ├── migrations/
│   ├── queries/
│   └── sqlc.yaml
├── web/
│   ├── src/
│   │   ├── app/
│   │   ├── components/
│   │   ├── features/
│   │   ├── hooks/
│   │   ├── lib/
│   │   ├── routes/
│   │   └── styles/
│   └── public/
├── tests/
│   ├── backend/
│   │   ├── unit/
│   │   └── integration/
│   ├── frontend/
│   │   ├── unit/
│   │   └── component/
│   ├── e2e/
│   ├── security/
│   ├── performance/
│   ├── fixtures/
│   ├── helpers/
│   └── config/
├── deploy/
│   ├── docker/
│   ├── proxy/
│   └── scripts/
├── docs/
│   ├── architecture/
│   ├── operations/
│   └── decisions/
├── .env.example
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
└── README.md
```

Nguyên tắc module backend:

- Mỗi domain module có `domain`, `service`, `repository` và `transport` khi cần.
- Handler chỉ parse/validate request, gọi service và map response; không chứa SQL hoặc business rule.
- Service nhận `ActorContext` gồm user, tenant, role và assignments; mọi truy cập nghiệp vụ đi qua policy check.
- Repository luôn nhận `tenantID` đối với dữ liệu tenant-scoped.
- Không tạo package dùng chung chung như `utils`; helper phải thuộc đúng platform/domain.

## 3. Chiến lược kiểm thử bắt buộc

### 3.1. Một test root duy nhất

Tất cả test case phải nằm dưới `tests/`. Không đặt `*_test.go` trong `internal/`, `cmd/` hoặc `db/queries`; không đặt `*.test.tsx`/`*.spec.tsx` trong `web/src`.

```text
tests/
├── backend/unit/             # Domain/service/policy tests, package black-box
├── backend/integration/      # SQLite, HTTP API, migration, job/outbox tests
├── frontend/unit/            # Formatter, schema, hooks và state thuần
├── frontend/component/       # Component/page với Testing Library
├── e2e/                      # Playwright user journeys
├── security/                 # Tenant isolation, auth, CSRF, upload, authorization
├── performance/              # Search/list/API smoke-load scenarios
├── fixtures/                 # JSON, CSV, CV mẫu vô danh, upload mẫu
├── helpers/                  # Factories, fake adapters, DB/app harness
└── config/                   # Vitest, Playwright và suite configuration
```

### 3.2. Quy ước test

- Backend tests import package qua public API; code production không export symbol chỉ để test.
- Các fake `AIProvider`, `MailProvider`, `ObjectStorage`, `MalwareScanner` nằm trong `tests/helpers`, không nằm trong production code.
- Mỗi test tạo database SQLite riêng trong temp directory, chạy migration thật và tự cleanup.
- Test không phụ thuộc thứ tự, thời gian hệ thống hoặc network; clock và ID generator được inject qua interface ở các service cần thiết.
- Fixture không chứa PII thật, secret thật hoặc CV thật.
- Frontend component tests dùng API mock ở network boundary; không mock chi tiết implementation nội bộ của component.
- E2E dùng seed API/admin command riêng cho test và mỗi scenario có tenant namespace riêng.
- Tên test theo mẫu `given_<context>_when_<action>_then_<result>` hoặc mô tả hành vi tương đương.

### 3.3. Lệnh kiểm thử chuẩn

- `make test-unit`: backend unit + frontend unit/component.
- `make test-integration`: backend integration và migration.
- `make test-e2e`: khởi tạo test stack rồi chạy Playwright.
- `make test-security`: tenant isolation và security suite.
- `make test-performance`: smoke-load có ngưỡng được cấu hình.
- `make test-all`: chạy toàn bộ suite theo thứ tự trên.
- CI lưu JUnit/coverage/Playwright artifacts khi test thất bại.

## 4. Dependency map và milestone

```text
WP-00 Decisions & contracts
  → WP-01 Repository scaffold
  → WP-02 Platform foundation
  → WP-03 Identity, tenant & workspace settings
  → WP-04 Async jobs, email & files
  → WP-05 Client management
  → WP-06 Jobs, JD, competencies & publishing
  → WP-07 Candidates, applications & pipeline
  → WP-08 Assessments
  → WP-09 Interviews & scorecards
  → WP-10 AI assistance
  → WP-11 Global search
  → WP-12 Reporting & data governance
  → WP-13 UX, accessibility & responsive hardening
  → WP-14 Security & resilience hardening
  → WP-15 System verification
  → WP-16 Release & operations handoff
```

Milestone:

- M1 — Foundation ready: WP-00 đến WP-04.
- M2 — Recruiter core flow: WP-05 đến WP-07.
- M3 — Evaluation flow: WP-08 đến WP-10.
- M4 — MVP feature complete: WP-11 đến WP-13.
- M5 — Production candidate: WP-14 đến WP-16.

## 5. WBS chi tiết

## WP-00 — Khóa quyết định và contract nền tảng

**Phụ thuộc:** Không.

**Mục tiêu:** Biến spec thành các contract kỹ thuật thống nhất trước khi sinh code/database.

### Task

- [x] **WBS-00.01 — Lập traceability matrix**
  - Ánh xạ FR-01…FR-14 sang module, endpoint, bảng dữ liệu và test suite.
  - Đánh dấu endpoint public, staff-session, candidate-magic-link và admin-only.
  - Lưu tại `docs/architecture/requirements-traceability.md`.
- [x] **WBS-00.02 — Chốt domain vocabulary**
  - Chốt enum role, job status, application terminal status, recommendation, question type và job state.
  - Phân biệt rõ `Candidate` với `Application`, `Tenant` với `Client`, assessment template với assessment version.
  - Lưu glossary tại `docs/architecture/domain-glossary.md`.
- [x] **WBS-00.03 — Chốt API conventions**
  - Chuẩn hóa JSON naming, UTC timestamp, UUID/ULID, pagination, filter, sort, error envelope và request ID.
  - Chọn optimistic concurrency bằng integer `version`; update nhận version và trả `409 conflict` khi lệch.
  - Chọn cookie session cho staff và bearer magic token scoped theo purpose cho candidate.
- [x] **WBS-00.04 — Tạo ADR**
  - Ghi quyết định modular monolith, SQLite WAL, database-backed outbox/job queue, REST/OpenAPI, S3-compatible storage và centralized test root.
  - Nêu trigger chuyển SQLite sang Turso/PostgreSQL và các giới hạn single writer.
- [x] **WBS-00.05 — Dựng OpenAPI skeleton**
  - Khai báo server, security schemes, common errors, pagination và health endpoints.
  - Tạo tag cho Identity, Workspace, Clients, Jobs, Candidates, Applications, Assessments, Interviews, AI, Search, Reports và Files.
- [x] **WBS-00.06 — Implementation Governance Gate**
  - Quy định source-of-truth hierarchy, workflow bắt buộc, architecture/tenant/API/UI/test rules cho mọi developer và coding agent.
  - Chuẩn hóa contribution workflow, compliance checklist và pull request evidence.
  - Cung cấp architecture-check script phát hiện test sai vị trí, production import test, generic package, SQL trong transport, icon library ngoài Lucide, migration version trùng và lỗi cấu trúc/local `$ref` OpenAPI.

**Hoàn thành khi:** Glossary, ADR, traceability matrix và OpenAPI skeleton được review; không còn cùng một trạng thái có nhiều tên khác nhau.

**Completion record (2026-07-23):**

- Glossary: `docs/architecture/domain-glossary.md`.
- Authorization matrix: `docs/architecture/authorization-matrix.md`.
- Traceability: `docs/architecture/requirements-traceability.md`.
- API conventions: `docs/architecture/api-conventions.md`.
- ADR index: `docs/decisions/README.md` (ADR-0001 đến ADR-0006).
- OpenAPI skeleton: `api/openapi.yaml`; YAML và toàn bộ local `$ref` đã được kiểm tra hợp lệ.
- Governance: `AGENTS.md`, `CONTRIBUTING.md`, `docs/architecture/compliance-checklist.md`, `.github/pull_request_template.md` và `scripts/check-architecture.sh`.
- Gate result: `./scripts/check-architecture.sh` pass; semantic OpenAPI lint và `make verify` được nối thêm trong WP-01.

## WP-01 — Khởi tạo repository và developer workflow

**Phụ thuộc:** WP-00.

### Task

- [x] **WBS-01.01 — Khởi tạo Go workspace**
  - Tạo `go.mod`, `cmd/api`, `cmd/worker`, `cmd/admin` và `internal` module skeleton.
  - Pin Go version; thêm `chi`, SQLite driver, `sqlc` workflow và migration tool.
  - Completion (2026-07-23): Go 1.26/toolchain 1.26.5; `chi/v5` 5.3.1; `modernc.org/sqlite` 1.54.0; `sqlc` 1.31.1 và `goose` 3.27.3 qua Go tool directives. Test evidence: `NFR-PLATFORM-001` và `NFR-PLATFORM-002` trong `tests/backend/unit/scaffold_test.go`. `go test`, `go vet`, ba command build và architecture gate đều pass.
- [x] **WBS-01.02 — Khởi tạo React application**
  - Tạo React + TypeScript + Vite trong `web/`.
  - Cài React Router, TanStack Query, React Hook Form, Zod, Tailwind CSS, shadcn/ui và Lucide Icons.
  - Thiết lập path alias, strict TypeScript và environment typing.
  - Completion (2026-07-23): React 19.2.8, Vite 8.1.5, TypeScript 6.0.3 (điều chỉnh từ 7.0.2 trong WBS-01.06 để dùng parser ESLint được hỗ trợ chính thức), React Router 8.3.0, TanStack Query 5.101.4, React Hook Form 7.82.0, Zod 4.4.3, Tailwind CSS 4.3.3, shadcn CLI 4.14.0 và Lucide React 1.25.0. Test evidence: `NFR-FRONTEND-001` đến `NFR-FRONTEND-004` trong `tests/frontend/unit/scaffold.test.mjs`. Scaffold test, strict typecheck, production build, production audit và architecture gate đều pass. Full audit không có high/critical; 3 moderate chỉ nằm trong dependency chain của shadcn dev CLI và không có non-breaking fix tại thời điểm pin.
- [x] **WBS-01.03 — Dựng design system cơ bản**
  - Khai báo semantic CSS variables cho background, foreground, primary, destructive, border và chart colors.
  - Cấu hình shadcn/ui; tạo Button, Input, Form, Dialog, Dropdown, Table, Badge, Tabs, Toast, Skeleton và Command.
  - Chỉ dùng Lucide cho icon; tạo wrapper chuẩn hóa size, stroke và accessible label.
  - Completion (2026-07-23): shadcn/ui preset Radix Nova dùng CSS variables và Lucide; semantic tokens có light/dark definitions cho surface, action, border và năm chart colors. Đã tạo đầy đủ primitive yêu cầu, với Toast facade dựa trên Sonner, cùng icon wrapper mặc định size 16/stroke 2 và phân biệt icon trang trí/có accessible label. Test evidence: `NFR-DESIGN-001` đến `NFR-DESIGN-005` trong `tests/frontend/unit/design-system.test.mjs`. Frontend unit tests, strict typecheck, production build, dependency checks và architecture gate đều pass; production audit có 0 vulnerability, full audit không có high/critical và giữ nguyên 3 moderate chỉ thuộc dependency chain của shadcn dev CLI để tránh breaking downgrade.
- [x] **WBS-01.04 — Khởi tạo test root**
  - Tạo đầy đủ cây `tests/` theo mục 3.
  - Cấu hình Go test package paths, Vitest include path ngoài `web/src` và Playwright test directory.
  - Tạo app harness, DB harness, render helper, fake clock và fake provider skeleton.
  - Completion (2026-07-23): đã tạo đủ centralized test tree, Go package path manifest, Vitest 4.1.10 + Testing Library/jsdom config và Playwright 1.61.1 config trong `tests/config`; toàn bộ include/testDir trỏ ra ngoài production source. Reusable app/SQLite DB/render harness, deterministic fake clock và AI/mail/storage/malware fake provider skeleton nằm trong `tests/helpers`. Test evidence: `NFR-TEST-001` đến `NFR-TEST-007` dưới `tests/backend`, `tests/frontend` và `tests/e2e`. Go test/vet, Node scaffold tests, Vitest unit/component, Playwright E2E smoke, frontend strict typecheck/build, dependency checks và architecture gate đều pass; production audit có 0 vulnerability và full audit không có high/critical.
- [x] **WBS-01.05 — Chuẩn hóa command**
  - Tạo Makefile cho generate, migrate, lint, build, test suites, dev và compose lifecycle.
  - Mọi command chạy từ repository root và trả exit code đúng.
  - Completion (reworked 2026-07-24): root `Makefile` cung cấp generate/sqlc, Goose migrate/status, lint, build, từng centralized test suite, ordered `test-all`, authoritative `verify`, API/worker/web dev và guarded Compose lifecycle targets. `make test-security` chọn các WP-02 case có tên `TestSEC_*`, chạy test thật và fail nếu không có case pass. Performance vẫn được defer đến owning work package: target riêng báo `NOT RUN` bằng exit non-zero, còn `test-all` ghi rõ deferral thay vì dùng skip làm bằng chứng pass. E2E vẫn chạy Playwright và chỉ tự khởi tạo Compose khi Docker khả dụng. Test evidence: `NFR-COMMAND-001` đến `NFR-COMMAND-006` trong `tests/frontend/unit/makefile.test.mjs` cùng các `SEC-*` backend tests. `make generate`, migration targets, `make lint`, `make build`, các runner relevant, negative performance runner, `make test-all`, `make verify` và architecture gate pass từ repository root.
- [x] **WBS-01.06 — Quality gates**
  - Go formatting/vet/static analysis; ESLint, TypeScript check và frontend build.
  - Kiểm tra OpenAPI, migration ordering và generated code không bị stale.
  - Completion (2026-07-23): `make lint` kiểm tra gofmt, `go vet`, Staticcheck 2026.1, type-aware ESLint 10, strict TypeScript 6.0, Redocly OpenAPI semantic lint, migration filename/version ordering và generated-code freshness; Go command cô lập `GOROOT` môi trường và dùng cache ghi được. Test evidence: `NFR-QUALITY-001` đến `NFR-QUALITY-004` trong `tests/frontend/unit/quality-gates.test.mjs`, gồm negative cases cho migration trùng/sai tên và generated output stale. `scripts/check-architecture.sh`, `make lint`, `make build`, `make test-unit`, `make test-integration` và authoritative `make verify` đều pass. Production dependency audit có 0 vulnerability; full audit giữ nguyên 3 moderate chỉ thuộc dependency chain của shadcn dev CLI và không có non-breaking fix.
- [x] **WBS-01.07 — Local environment**
  - Tạo `.env.example`, Dockerfile multi-stage, Docker Compose development và README quick start.
  - Không commit secret; local data dùng volume rõ ràng.
  - Completion (R-01 rework 2026-07-24): thêm public local defaults trong `.env.example`, root `.gitignore`/`.dockerignore` chặn secret và generated data, multi-stage Dockerfile build API/worker/admin cùng frontend và chạy runtime bằng non-root user, Compose development cho API/web với named volume `recruitment-automation-app-data`, cùng native/container quick start trong `README.md`. Native dev targets nạp `.env` khi có; E2E tự dùng Compose khi Docker daemon khả dụng và vẫn chạy scaffold smoke khi daemon vắng mặt. Hai cookie placeholder trong `.env.example` và Compose được kiểm tra đồng nhất bởi `NFR-LOCAL-008`; production validation từ chối cả hai giá trị công khai. R-01 pass bằng config/process/security tests, architecture gate và `make verify`; các finding R-02/R-08 của task này vẫn được theo dõi riêng.

**Test/acceptance:** `make build`, `make lint` và test smoke ở từng runner đều chạy thành công từ clean checkout.

## WP-02 — Platform foundation, database và cross-cutting concerns

**Phụ thuộc:** WP-01.

### Task

- [x] **WBS-02.01 — Configuration**
  - Load/validate app mode, HTTP address, DB path, cookie keys, storage, SMTP, AI, limits và observability.
  - Fail fast nếu thiếu production secret hoặc cấu hình không an toàn.
  - Completion (R-01 rework 2026-07-24): thêm typed configuration trong `internal/platform/config` cho toàn bộ nhóm cấu hình yêu cầu, conditional validation cho filesystem/S3, SMTP và AI, giới hạn body/upload/timeout, log level/metrics, cùng production guards cho persistent path, cookie key mẫu, SMTP TLS và provider HTTPS. Production guard khóa explicit cả hai cookie placeholder công khai trong repository bên cạnh pattern defense-in-depth, đồng thời từ chối key bị thiếu mà không đưa value vào error. API/worker/admin đều load configuration trước lifecycle và exit non-zero. Test evidence: `NFR-CONFIG-001` đến `NFR-CONFIG-007`, `SEC-CONFIG-001` và `NFR-LOCAL-008`; exact hash/block placeholder và missing-key process cases đều pass cho cả ba entrypoint, production key hợp lệ vẫn load. R-01 pass bằng config/process/security tests, architecture gate và `make verify`; R-08 Compose provider contract vẫn được theo dõi riêng. Không đổi OpenAPI hoặc database vì task không thêm endpoint/schema.
- [x] **WBS-02.02 — Database runtime**
  - Mở SQLite với WAL, foreign keys, busy timeout và connection limits phù hợp single writer.
  - Cung cấp transaction runner, health check và graceful close.
  - Completion (2026-07-24): thêm SQLite runtime trong `internal/platform/database` với WAL, enforced foreign keys, busy timeout 5 giây, pool giới hạn một connection cho single-writer deployment, startup verification, health query, idempotent graceful close và transaction runner commit/rollback. DB test harness dùng cùng production runtime. Test evidence: `NFR-DATABASE-001` đến `NFR-DATABASE-005` trong `tests/backend/integration/database_runtime_test.go`, bao phủ pragma/connection limit, foreign-key enforcement, commit/rollback, competing writers và health/close. `scripts/check-architecture.sh`, Go vet/Staticcheck cho package liên quan, integration tests và authoritative `make verify` đều pass; không đổi OpenAPI hoặc migration vì task không thêm endpoint/schema.
- [x] **WBS-02.03 — Migration baseline**
  - Tạo bảng schema version và migration runner qua `cmd/admin migrate`.
  - Quy ước migration forward-only ở production; bổ sung backup/runbook trước migration phá vỡ tương thích.
  - Completion (2026-07-24): thêm baseline migration `00001`, embed versioned SQL vào admin binary, Goose adapter tạo `schema_versions`, apply pending migration idempotently và cung cấp status không làm lộ type của provider. `cmd/admin migrate`/`migrate status` dùng cấu hình và SQLite runtime production; không expose lệnh down, Make targets đi qua admin runner. Runbook quy định migration production forward-only, expand/contract, consistent online backup + manifest, restore rehearsal và recovery cho thay đổi không tương thích. Test evidence: `NFR-MIGRATION-001` đến `NFR-MIGRATION-003` trong `tests/backend/integration/migration_test.go` và `NFR-MIGRATION-004` trong `tests/frontend/unit/migration-packaging.test.mjs`, bao phủ clean migration, version table/status, idempotency, atomic rollback khi SQL lỗi, CLI forward-only và Docker build input cho embedded migration. Migration ordering, manual `make migrate`/`make migrate-status`, architecture gate, build, race-enabled integration tests và authoritative `make verify` đều pass; không đổi OpenAPI hoặc domain schema vì task chỉ thiết lập migration baseline.
- [x] **WBS-02.04 — ID, clock và concurrency**
  - Tạo interface `IDGenerator`, `Clock` và transaction boundary có thể inject.
  - Chuẩn hóa `created_at`, `updated_at`, `deleted_at`, `version`.
  - Completion (2026-07-24): thêm injectable `idgen.IDGenerator` với production UUIDv4 dùng `crypto/rand`, injectable `clock.Clock` với UTC system clock, deterministic fake ID/clock support dưới `tests/helpers`, và `database.TransactionRunner` nhận `DBTX` tương thích `database/sql`/sqlc thay vì buộc application service vào concrete `*sql.Tx`. Thêm persistence metadata lifecycle chuẩn hóa UTC `created_at`/`updated_at`/`deleted_at`, initial `version=1` và tăng version đúng một lần mỗi mutation, cùng tài liệu SQL optimistic-update/tenant-scope mapping. Test evidence: `NFR-PRIMITIVES-001`, `NFR-PRIMITIVES-002`, `NFR-CONCURRENCY-001` trong `tests/backend/unit/platform_primitives_test.go` và `NFR-CONCURRENCY-002` trong `tests/backend/integration/database_runtime_test.go`, bao phủ UUIDv4/ID injection, clock injection/UTC, metadata lifecycle và injectable transaction commit/rollback. Architecture gate, Go vet/Staticcheck, build, backend tests với race detector và authoritative `make verify` đều pass; không đổi OpenAPI hoặc migration vì task không thêm endpoint hay domain table.
- [x] **WBS-02.05 — HTTP middleware**
  - Request ID, recovery, structured access log, body limit, CORS theo allowlist, security headers và timeout.
  - Map domain error sang error envelope; không leak stack/SQL/PII.
  - Completion (2026-07-24): root chi router nhận typed middleware options và áp dụng validated/generated request ID, structured access log chỉ gồm method/path không query, status/bytes/duration, panic recovery không log panic value/stack, declared + streaming body limits, exact-origin credentialed CORS/preflight, API security/no-store headers, production HSTS và buffered request timeout trả `503`. Thêm transport-independent `apperror` với canonical safe messages và HTTP mapper cho standard `code/message/details/request_id`; unknown error, SQL text, panic value và query/token luôn map thành redacted `internal_error`. `APP_CORS_ALLOWED_ORIGINS` được thêm vào typed config, local/Compose examples và production validation (HTTPS only, không wildcard/path/query/credentials). Test evidence: `NFR-HTTP-001` đến `NFR-HTTP-007` trong `tests/backend/integration/http_middleware_test.go`, bao phủ request ID, panic/log redaction, hai dạng body overflow, allowlist CORS, security headers, timeout và known/unknown error mapping; config tests cũng bao phủ allowlist validation. Architecture gate, Go vet/Staticcheck, middleware tests với race detector chạy lặp 10 lần, build và authoritative `make verify` đều pass; OpenAPI không đổi vì request ID và error envelope contract đã tồn tại, migration không áp dụng.
- [x] **WBS-02.06 — ActorContext và policy framework**
  - Khai báo actor type staff/candidate/system, tenant hiện tại, role và assignments.
  - Tạo policy helpers deny-by-default; handler bắt buộc resolve actor trước service call.
  - Completion (2026-07-24): thêm immutable, validated `auth.ActorContext` cho staff/candidate/system với canonical staff role, client/job/interview assignment và assignment capability; candidate không thể trở thành membership role. Policy helpers mặc định deny và kiểm tra explicit actor type/role, tenant, assignment và capability; tenant hoặc assignment ngoài scope trả `resource_not_found`, còn action không được cấp quyền trả `forbidden`. Protected HTTP route dùng resolver middleware để xác thực, resolve current tenant và gắn actor vào request context trước handler/service; resolution lỗi hoặc context không hợp lệ trả error envelope và không gọi service. Test evidence: `NFR-AUTHZ-001` đến `NFR-AUTHZ-003`, `SEC-AUTHZ-001`, `SEC-AUTHZ-002`, `SEC-TENANT-001`, `SEC-AUTHN-001` và `SEC-AUTHN-002` trong `tests/backend/unit/actor_policy_test.go` và `tests/backend/integration/actor_middleware_test.go`. Race-enabled backend tests, architecture gate, Go vet/Staticcheck, build và authoritative `make verify` đều pass; không đổi OpenAPI hoặc migration vì task chỉ tạo platform policy/resolution framework, chưa thêm endpoint hay persistence.
- [x] **WBS-02.07 — Audit core**
  - Tạo `audit_events` append-only và audit writer dùng trong cùng transaction nghiệp vụ.
  - Redact field nhạy cảm và cấm update/delete qua application repository.
  - Completion (2026-07-24): thêm migration `00002_audit_events` với public ID, tenant/actor/action/resource/request ID, redacted changes JSON, UTC timestamp và tenant-time index; database triggers bảo vệ append-only trước mọi `UPDATE`/`DELETE`. sqlc application repository chỉ sinh `InsertAuditEvent`; `audit.Writer` nhận chính `database.DBTX` từ transaction nghiệp vụ, derive tenant/actor từ validated `ActorContext`, dùng injectable ID/clock và redact đệ quy password/secret/token/cookie/CSRF/email/CV/resume/assessment answer/AI context/search query/file binary trước khi insert. Test evidence: `FR13-UNIT-001`, `FR13-INT-001` đến `FR13-INT-003` và `SEC-AUDIT-001` trong `tests/backend/unit/audit_writer_test.go` và `tests/backend/integration/audit_writer_test.go`, cùng migration regression trong `tests/backend/integration/migration_test.go`; bao phủ canonical record, nested redaction, business+audit commit/rollback, invalid actor và direct update/delete rejection. Migration/generated-code checks, race-enabled backend tests, architecture gate, Go vet/Staticcheck, build và authoritative `make verify` đều pass; OpenAPI không đổi vì `/audit-events` read API thuộc WBS-12.05 và task này chỉ tạo persistence/writer core.
- [x] **WBS-02.08 — Health và observability baseline**
  - `/health/live`, `/health/ready`, structured logs và metrics registry.
  - Readiness kiểm tra DB; không gọi AI/SMTP trong health request.
  - Completion (2026-07-24): triển khai API lifecycle và public `/api/v1/health/live`, `/api/v1/health/ready` đúng OpenAPI; liveness không chạm dependency, readiness chỉ nhận/call `DatabaseChecker`, trả database check hoặc redacted `503 service_unavailable` và không có AI/SMTP/provider dependency. Thêm concurrency-safe process metrics registry có toggle, counter/gauge/duration snapshot; HTTP middleware ghi request/error/latency baseline. Thêm JSON operational logger theo configured level, UTC timestamp và sensitive-key redaction; access log giữ request/method/path/status/bytes/latency, bổ sung actor ID cùng tenant hash sau actor resolution mà không log tenant thô. API mở SQLite, phục vụ router và graceful shutdown; README local lifecycle được đồng bộ. Test evidence: `NFR-HEALTH-001` đến `NFR-HEALTH-003` và `NFR-OBSERVABILITY-001` đến `NFR-OBSERVABILITY-005` trong `tests/backend/unit/observability_test.go`, `tests/backend/integration/health_observability_test.go` và `tests/backend/integration/actor_middleware_test.go`; bao phủ health contract/dependency isolation/failure redaction, logger, metrics enable/disable/concurrency và masked tenant log. Local binary smoke cho cả hai endpoint, architecture gate, Go vet/Staticcheck, OpenAPI lint, build, race-enabled backend tests và authoritative `make verify` đều pass; không đổi schema/migration và OpenAPI không đổi vì health contract đã được khóa từ WP-00.

**Test:** DB pragma/migration, rollback transaction, error mapping, request ID, panic recovery, tenant policy deny-by-default và audit append-only trong `tests/backend`.

## WP-03 — Identity, tenant và Workspace Settings

**Phụ thuộc:** WP-02.

### Data/migration

- [ ] **WBS-03.01** — Tạo `users`, `tenants`, `tenant_settings`, `memberships`, `invitations`, `sessions`, `user_preferences` và index/constraint.
- [ ] **WBS-03.02** — Seed role cố định: Owner, Admin, Recruiter, Hiring Manager, Interviewer; bảo đảm mỗi tenant có đúng một Owner đang hoạt động tối thiểu.

### Backend/API

- [ ] **WBS-03.03 — Password và session auth**
  - Argon2id hashing, login/logout/current session, session rotation, expiry và revoke.
  - Cookie HttpOnly/Secure/SameSite và CSRF protection cho mutation.
- [ ] **WBS-03.04 — Tenant context/switching**
  - Liệt kê tenant user tham gia, chọn tenant hiện tại và kiểm tra membership active.
  - Không nhận `tenant_id` tùy ý từ payload cho resource tenant-scoped.
- [ ] **WBS-03.05 — Invitation lifecycle**
  - Owner/Admin gửi, resend, revoke; người nhận accept một lần, đặt mật khẩu hoặc liên kết user hiện có.
  - Ngăn Admin tạo Owner hoặc thay đổi Owner.
- [ ] **WBS-03.06 — Member administration**
  - List/filter members, change role, deactivate/reactivate và transfer ownership.
  - Chặn deactivate Owner cuối cùng và self-lockout không hợp lệ.
- [ ] **WBS-03.07 — Workspace settings API**
  - Get/update name, logo asset, brand colors, locale, timezone, date format, default theme, career branding và sender/reply-to.
  - Validate IANA timezone, locale allowlist, email và CSS color; update có version và audit.
- [ ] **WBS-03.08 — User preference API**
  - Lưu `light|dark|system`; preference user ưu tiên hơn tenant default, tenant default ưu tiên hơn system default.

### Frontend

- [ ] **WBS-03.09 — Auth pages** — Login, invitation acceptance, expired/revoked state và logout.
- [ ] **WBS-03.10 — App shell** — Sidebar, header, workspace switcher, breadcrumb, user menu và permission-aware navigation.
- [ ] **WBS-03.11 — Theme provider**
  - Áp dụng theme trước first paint, theo dõi system theme và lưu preference.
  - Map brand colors qua CSS variables cho cả light/dark với fallback khi contrast không đạt.
- [ ] **WBS-03.12 — Workspace Settings page**
  - Tabs General, Branding, Localization, Email và Members.
  - Preview logo/màu/theme; dirty-state warning; chỉ Owner/Admin thấy action cập nhật.

**Test:** Session/CSRF, invitation expiry/reuse, cross-tenant switching, Owner invariants, settings validation, theme precedence, no-flash behavior và settings isolation giữa hai tenant.

## WP-04 — Background jobs, email và file assets

**Phụ thuộc:** WP-03.

### Task

- [ ] **WBS-04.01 — Job/outbox schema**
  - Tạo jobs/outbox với type, payload, attempts, scheduled time, lease, status, last error và idempotency key.
  - Claim job bằng transaction; xử lý retry exponential backoff và dead-letter state.
- [ ] **WBS-04.02 — Worker runtime**
  - Worker poll, concurrency có giới hạn, graceful shutdown, lease recovery và metrics.
  - Register typed handlers; payload có schema/version.
- [ ] **WBS-04.03 — Mail adapter**
  - Interface gửi text/HTML, SMTP implementation và fake implementation.
  - Template render/preview; sender/reply-to lấy từ tenant settings với platform fallback.
- [ ] **WBS-04.04 — Notification lifecycle**
  - Lưu notification, enqueue trong cùng transaction, delivery state và failure reason đã redact.
  - Idempotency ngăn gửi trùng khi worker retry.
- [ ] **WBS-04.05 — Object storage adapter**
  - Filesystem implementation cho local; S3-compatible implementation cho production/MinIO.
  - Storage key không chứa tên/email; signed URL ngắn hạn hoặc authenticated download.
- [ ] **WBS-04.06 — Upload pipeline**
  - Multipart limits, MIME sniffing, extension allowlist, checksum, quarantine, scanner adapter và clean/rejected state.
  - Chỉ resource owner/authorized staff tải tệp clean.
- [ ] **WBS-04.07 — File UI**
  - Reusable upload component có progress, validation, retry, remove và scan state.

**Test:** Worker crash/reclaim, duplicate delivery, SMTP failure, invalid template, traversal filename, spoofed MIME, oversized file, malware rejection, signed URL expiry và cross-tenant file access.

## WP-05 — Client management và assignments

**Phụ thuộc:** WP-03; dùng audit từ WP-02.

### Task

- [ ] **WBS-05.01** — Migration cho `clients`, `client_contacts`, `assignments`, tags và indexes tenant-scoped.
- [ ] **WBS-05.02** — Client CRUD service/API với status, contact, notes, pagination/filter/sort và optimistic update.
- [ ] **WBS-05.03** — Assignment API cho Recruiter/Hiring Manager/Interviewer; chỉ gán membership active cùng tenant.
- [ ] **WBS-05.04** — Policy theo role + assignment; recruiter/hiring manager chỉ thấy client được phân công theo rule đã chốt.
- [ ] **WBS-05.05** — Client list/detail/create/edit UI, contacts, assigned members, empty/error/loading states.
- [ ] **WBS-05.06** — Audit create/update/archive và assignment changes.

**Test:** CRUD validation, duplicate client handling, pagination, invalid assignment, cross-tenant ID injection và UI permissions.

## WP-06 — Jobs, JD, competencies, pipeline template và public publishing

**Phụ thuộc:** WP-05, WP-04 cho logo/file nếu dùng.

### Data/domain

- [ ] **WBS-06.01** — Migration cho `jobs`, `job_description_versions`, `competencies`, `pipeline_stages`, `application_form_fields` và indexes/unique slug.
- [ ] **WBS-06.02** — Job state machine `draft → pending_approval → published ↔ paused → closed → archived`; định nghĩa action/role hợp lệ.
- [ ] **WBS-06.03** — JD versioning/approval; published job luôn trỏ đến approved version bất biến.
- [ ] **WBS-06.04** — Competency CRUD với weight/rubric validation; tổng trọng số theo policy thống nhất.
- [ ] **WBS-06.05** — Pipeline editor/template; stage key ổn định, label/order tùy chỉnh, terminal status không bị xóa.
- [ ] **WBS-06.06** — Application form builder cho standard/custom fields, required flag, order và public-safe schema.

### API/UI

- [ ] **WBS-06.07** — Staff API cho job, versions, competencies, stages, form và publish actions.
- [ ] **WBS-06.08** — Public job API chỉ trả approved/public fields, branding và open status.
- [ ] **WBS-06.09** — Job list/detail wizard gồm Basics, JD, Competencies, Pipeline, Application Form, Preview và Publish.
- [ ] **WBS-06.10** — Public career/job pages responsive, SEO metadata, closed/not-found state và tenant branding.

**Test:** State transitions, publish prerequisites, slug collision, immutable approved JD, invalid pipeline, hidden fields không leak qua public API và dark/light public page.

## WP-07 — Candidates, applications, talent pool và pipeline operations

**Phụ thuộc:** WP-06, WP-04.

### Data/domain

- [ ] **WBS-07.01** — Migration cho `candidates`, `candidate_contacts`, `candidate_tags`, `applications`, `application_answers`, `application_events`, `magic_links` và relations tới file.
- [ ] **WBS-07.02** — Candidate normalization/dedup suggestion theo normalized email/phone; không auto-merge.
- [ ] **WBS-07.03** — Constraint một active application/candidate/job; define reopen behavior cho Admin.
- [ ] **WBS-07.04** — Application transition service, terminal reason requirement, optimistic version và append timeline trong cùng transaction.
- [ ] **WBS-07.05** — Magic link service dùng hashed token, purpose, expiry, single-use và revoke.

### Public application

- [ ] **WBS-07.06** — Submit public form với consent, anti-spam/rate limit, CV upload reference và server-side field validation.
- [ ] **WBS-07.07** — Transaction tạo/cập nhật candidate, application, answers, first timeline event và confirmation notification.
- [ ] **WBS-07.08** — Candidate access endpoint theo magic link, chỉ trả application/resource đúng purpose.

### Staff UI/API

- [ ] **WBS-07.09** — Talent pool API/UI: list, filter, tags, detail, CV, history và duplicate suggestion.
- [ ] **WBS-07.10** — Application list/board/detail: filters, owner, stage move, terminal decision, timeline và bulk actions có giới hạn.
- [ ] **WBS-07.11** — Conflict UI: khi version mismatch, reload server state và yêu cầu user áp dụng lại thay đổi.
- [ ] **WBS-07.12** — Export CSV theo quyền và audit; escape spreadsheet formula injection.

**Test:** Public submission, duplicate detection, magic link misuse, terminal reasons, simultaneous stage move, bulk partial failure policy, tenant isolation, candidate privacy và CSV injection.

**Milestone M2 acceptance:** Recruiter tạo client/job và xử lý một application từ public form qua pipeline đến terminal state mà chưa cần assessment/interview/AI.

## WP-08 — Assessment và submission

**Phụ thuộc:** WP-07, WP-04.

### Data/domain

- [ ] **WBS-08.01** — Migration cho assessment templates/versions, questions/options, invitations, attempts, submissions, answers và reviews.
- [ ] **WBS-08.02** — Question model cho single choice, multiple choice, free text và file upload; validate type-specific payload.
- [ ] **WBS-08.03** — Immutable assessment version sau khi có invitation/submission; edit tạo version mới.
- [ ] **WBS-08.04** — Invitation policy: deadline, duration, attempts, extension, magic link và application association.
- [ ] **WBS-08.05** — Server-side scoring cho objective questions; snapshot question/score tại invitation version.
- [ ] **WBS-08.06** — Manual review/rubric và final score; AI score để field riêng, không ghi đè reviewer score.

### API/UI

- [ ] **WBS-08.07** — Question bank và assessment builder UI với reorder, preview và validation summary.
- [ ] **WBS-08.08** — Assign/send assessment từ application; notification và delivery status.
- [ ] **WBS-08.09** — Candidate assessment shell: instructions, timer dựa server time, autosave, reconnect và submit confirmation.
- [ ] **WBS-08.10** — Review UI cho objective/manual answers, rubric, revision và result summary.

**Test:** Không leak đáp án/rubric, objective scoring, deadline boundary, extension, max attempts, autosave idempotency, two-tab submit, file answer access, immutable version và reviewer permissions.

## WP-09 — Interviews, scorecards và quyết định

**Phụ thuộc:** WP-07; competency từ WP-06; email từ WP-04.

### Task

- [ ] **WBS-09.01** — Migration cho `interviews`, participants, scorecard templates, scorecards, revisions và decisions.
- [ ] **WBS-09.02** — Interview create/reschedule/cancel với UTC storage, IANA timezone display, external meeting URL và overlap warning.
- [ ] **WBS-09.03** — Participant authorization: interviewer chỉ thấy assigned interview/application fields cần thiết.
- [ ] **WBS-09.04** — Notification jobs cho create/reschedule/cancel/reminder; idempotent theo event/version.
- [ ] **WBS-09.05** — Scorecard template từ competencies/rubric; assigned reviewer submit một lần.
- [ ] **WBS-09.06** — Scorecard revision bất biến và audit; edit sau submit tạo revision mới.
- [ ] **WBS-09.07** — Aggregate view hiển thị từng reviewer, missing reviews, variance và recommendation; không che disagreement.
- [ ] **WBS-09.08** — Interview calendar/list/detail UI, reschedule flow, scorecard form và decision panel.

**Test:** Timezone/DST, overlap, invalid URL, reminder duplicate, unauthorized interviewer, immutable revision, aggregate correctness và cancel/reschedule email.

## WP-10 — AI assistance có kiểm duyệt

**Phụ thuộc:** WP-06, WP-07, WP-08, WP-09; job system từ WP-04.

### Foundation

- [ ] **WBS-10.01** — Định nghĩa `AIProvider` cho structured generation, usage, timeout, provider/model metadata và typed errors.
- [ ] **WBS-10.02** — Implement một OpenAI-compatible adapter và fake adapter; secret/config không lộ ra client/log.
- [ ] **WBS-10.03** — Migration `ai_artifacts`, prompt versions, source references, status, usage và human approval fields.
- [ ] **WBS-10.04** — Redaction/context builder: chỉ lấy field được phép, tách tenant, giới hạn token và không suy đoán protected attributes.
- [ ] **WBS-10.05** — Async AI job với timeout, retry có giới hạn, schema validation và failed state có thể retry thủ công.

### Use cases

- [ ] **WBS-10.06** — JD/competency generation; output vào draft, không auto-publish.
- [ ] **WBS-10.07** — Assessment/interview question + rubric generation; người dùng review trước khi thêm.
- [ ] **WBS-10.08** — CV summary/evidence matching; hiển thị source evidence và disclaimer.
- [ ] **WBS-10.09** — Submission/scorecard summary và candidate consideration suggestion; không tự move/reject/hire.
- [ ] **WBS-10.10** — AI review UI chung: pending/running/failed/completed, accept/edit/reject và metadata.

**Test:** Provider disabled, timeout/rate-limit/schema error, retry, redaction, cross-tenant context leak, protected attribute prompt guard, approval requirement và không có side effect lên application decision.

## WP-11 — Global workspace search

**Phụ thuộc:** WP-05 đến WP-07; mở rộng index khi WP-08/WP-09 hoàn thành.

### Task

- [ ] **WBS-11.01 — Search contract**
  - Query từ 2–100 ký tự, max result cố định, group type, title, subtitle, URL và match metadata.
  - Resource tối thiểu: client, job, candidate, application; assessment/interview có thể thêm nếu đáp ứng cùng policy.
- [ ] **WBS-11.02 — SQLite search repository**
  - Tạo normalized searchable columns/index hoặc FTS table + synchronization strategy.
  - Mọi query bắt buộc tenant scope, soft-delete filter và permission/assignment predicate.
- [ ] **WBS-11.03 — Search service/API**
  - Sanitize query, per-user rate limit, timeout và không log raw query.
  - Kết quả chỉ là navigation hint; resource endpoint vẫn authorize lại.
- [ ] **WBS-11.04 — Command palette UI**
  - shadcn/ui Command, mở bằng header hoặc `Cmd/Ctrl + K`, debounce, grouped results và recent destinations cục bộ nếu được phép.
  - Keyboard navigation, screen-reader announcement, loading/empty/error state và đóng sau navigation.
- [ ] **WBS-11.05 — Search abstraction**
  - Interface không phụ thuộc SQLite result type để sau này thay bằng external search service.

**Test:** Tenant/assignment filtering, deleted/private resource, query boundaries, special characters, permission revoked after result, keyboard flow, focus restore và p95 smoke target.

## WP-12 — Reporting, audit UI và data governance

**Phụ thuộc:** WP-07 đến WP-09.

### Task

- [ ] **WBS-12.01** — Reporting queries cho application count theo client/job/source/stage, stage duration, time-to-hire và completion/conversion rate.
- [ ] **WBS-12.02** — Chốt metric definitions và timezone boundary; loại dữ liệu test/archived theo rule rõ ràng.
- [ ] **WBS-12.03** — Dashboard API/UI với date range, client/job filters, empty state và permission scope.
- [ ] **WBS-12.04** — CSV export background job, authorized download, formula escaping, expiry và audit.
- [ ] **WBS-12.05** — Audit log API/UI admin-only với actor/action/resource/date filters; không expose secret/PII payload.
- [ ] **WBS-12.06** — Retention settings và scheduled cleanup cho rejected/inactive candidates.
- [ ] **WBS-12.07** — Candidate data access/correction/delete request workflow; legal hold/active application guard nếu áp dụng.
- [ ] **WBS-12.08** — Soft-delete và hard-delete admin job xóa DB + file assets an toàn, idempotent và có audit tombstone.

**Test:** Metric calculation, timezone boundary, permission-filtered report, large CSV, formula injection, retention selection, hard-delete retry và audit immutability.

## WP-13 — UX, responsive và accessibility hardening

**Phụ thuộc:** Feature UI WP-03 đến WP-12.

### Task

- [ ] **WBS-13.01 — App-wide UI inventory**
  - Thay component tự phát bằng shadcn/ui primitives; loại icon library ngoài Lucide.
  - Chuẩn hóa button hierarchy, form layout, dialogs, tables, badges và destructive confirmation.
- [ ] **WBS-13.02 — Theme audit**
  - Kiểm tra toàn bộ page ở light/dark/system và custom tenant branding.
  - Loại hard-coded color; bảo đảm focus/hover/disabled/error/graph states đủ contrast.
- [ ] **WBS-13.03 — Responsive audit**
  - Desktop, tablet và mobile web; bảng có column priority hoặc card fallback.
  - Sidebar collapse, dialog/drawer behavior và touch target.
- [ ] **WBS-13.04 — Accessibility audit**
  - Keyboard-only, focus order/trap/restore, labels/descriptions, live region, semantic heading và error summary.
  - Icon-only action có tooltip + accessible name; decorative icon `aria-hidden`.
- [ ] **WBS-13.05 — State consistency**
  - Loading skeleton, empty state, inline validation, retryable error, forbidden/not-found và optimistic conflict.
- [ ] **WBS-13.06 — Localization readiness**
  - Tách display strings, formatter timezone/date/number và tenant default locale; MVP chưa bắt buộc dịch nhiều ngôn ngữ.

**Test:** Component accessibility assertions, keyboard navigation, theme snapshots có chọn lọc, responsive E2E viewports và no-console-error check.

## WP-14 — Security, privacy, performance và resilience hardening

**Phụ thuộc:** Feature complete WP-03 đến WP-13.

### Security

- [ ] **WBS-14.01** — Lập authorization matrix và chạy suite tenant isolation cho mọi resource ID/endpoint.
- [ ] **WBS-14.02** — Kiểm tra session fixation, cookie flags, CSRF, login/magic-link rate limit, token replay và user enumeration.
- [ ] **WBS-14.03** — Kiểm tra upload/download: MIME spoof, traversal, malware status, signed URL, object ownership và content disposition.
- [ ] **WBS-14.04** — Kiểm tra XSS ở JD, notes, custom form, AI output và email preview; sanitize tại đúng boundary.
- [ ] **WBS-14.05** — Secret/PII/log audit và dependency vulnerability scan; xử lý toàn bộ critical/high finding.

### Performance/resilience

- [ ] **WBS-14.06** — Seed dataset đại diện và chạy API smoke-load cho lists, application board, search và dashboard; xác nhận p95 mục tiêu.
- [ ] **WBS-14.07** — Kiểm tra SQLite contention, transaction duration, indexes và query plans; loại N+1.
- [ ] **WBS-14.08** — Fault injection cho SMTP, AI, storage, scanner, worker restart và DB busy; UI/API phải degrade an toàn.
- [ ] **WBS-14.09** — Backup database + file manifest, off-host upload, retention và restore verification.
- [ ] **WBS-14.10** — Disk usage guard, graceful shutdown, readiness during migration và dead-letter operational flow.

**Test location:** Toàn bộ scenario nằm ở `tests/security` và `tests/performance`; script harness dùng chung nằm ở `tests/helpers`, không đặt trong production module.

## WP-15 — System verification và MVP acceptance

**Phụ thuộc:** WP-14.

### Task

- [ ] **WBS-15.01 — Clean environment verification**
  - Build Docker images từ clean checkout, migrate empty DB, seed Owner và khởi động stack.
- [ ] **WBS-15.02 — E2E journey: tenant setup**
  - Owner login, cấu hình workspace/branding/theme, mời recruiter và tạo client/assignments.
- [ ] **WBS-15.03 — E2E journey: recruiting**
  - Recruiter tạo/duyệt/publish job; candidate apply; recruiter xử lý pipeline và export.
- [ ] **WBS-15.04 — E2E journey: assessment**
  - Recruiter tạo/gửi assessment; candidate autosave/submit; reviewer chấm và xem result.
- [ ] **WBS-15.05 — E2E journey: interview**
  - Schedule/reschedule, notifications, interviewer scorecard và final decision.
- [ ] **WBS-15.06 — E2E journey: AI fallback**
  - AI success → review/accept; AI failure/disabled → hoàn tất cùng workflow bằng thủ công.
- [ ] **WBS-15.07 — E2E journey: search/settings**
  - `Cmd/Ctrl + K`, permission-scoped results, keyboard navigation, theme persistence và tenant branding isolation.
- [ ] **WBS-15.08 — Cross-tenant attack suite**
  - Thử thay ID/slug/file/search/export/assignment ở mọi API; tất cả bị deny mà không leak existence.
- [ ] **WBS-15.09 — Acceptance report**
  - Cập nhật traceability matrix với test IDs/result; ghi known limitations và deferred roadmap.

**Milestone M5 gate:** `make test-all` xanh; không còn critical/high security finding; backup/restore pass; toàn bộ FR có test hoặc acceptance evidence.

## WP-16 — Release, deployment và vận hành

**Phụ thuộc:** WP-15.

### Task

- [ ] **WBS-16.01 — Production Compose**
  - API, worker, reverse proxy và storage service/volume; resource limits, restart policy, healthcheck và persistent paths.
- [ ] **WBS-16.02 — TLS và network**
  - Public exposure chỉ qua reverse proxy; DB/internal storage không public; security headers và upload limits đồng bộ.
- [ ] **WBS-16.03 — Secret/configuration handoff**
  - Production checklist cho session/CSRF keys, SMTP, AI, object storage, backup và observability.
- [ ] **WBS-16.04 — Migration/deploy runbook**
  - Pre-deploy backup, migration, health verification, smoke test và rollback image; mô tả xử lý migration không rollback được.
- [ ] **WBS-16.05 — Operations runbook**
  - Restore, dead-letter retry, stuck job, disk full, SQLite busy, provider outage, revoke session và data deletion.
- [ ] **WBS-16.06 — Monitoring/alerts**
  - API error/latency, queue depth/failure, email/AI failure, disk/storage, backup freshness và readiness.
- [ ] **WBS-16.07 — Initial production setup**
  - Chạy migration, tạo Owner qua `cmd/admin`, cấu hình tenant đầu tiên và thực hiện smoke journey không dùng dữ liệu thật.

**Hoàn thành khi:** Có deployment có thể lặp lại, rollback/restore đã diễn tập, alert hoạt động và Owner có thể bắt đầu onboarding agency.

## 6. Traceability tóm tắt

| Spec | Work package chính | Test suite chính |
|---|---|---|
| FR-01 Workspace/members/settings | WP-03 | backend unit/integration, frontend component, E2E |
| FR-02 Client | WP-05 | backend unit/integration, frontend component |
| FR-03 Job/JD/competency | WP-06 | backend unit/integration, E2E |
| FR-04 Public job/application form | WP-06, WP-07 | integration, security, E2E |
| FR-05 Candidate/talent pool | WP-07 | unit, integration, security |
| FR-06 Pipeline/application | WP-07 | unit, integration, E2E |
| FR-07 Assessment | WP-08 | unit, integration, E2E |
| FR-08 Interview scheduling | WP-09 | unit, integration, E2E |
| FR-09 Scorecard/decision | WP-09 | unit, integration, E2E |
| FR-10 AI | WP-10 | unit, integration, security, E2E |
| FR-11 Email/notification | WP-04 và feature packages | integration, E2E |
| FR-12 Reporting | WP-12 | unit, integration, performance |
| FR-13 Audit/data governance | WP-02, WP-12 | integration, security |
| FR-14 Global search | WP-11 | unit, integration, component, performance, E2E |
| NFR security/privacy | WP-14 | security |
| NFR performance/recovery | WP-14, WP-16 | performance, integration, operations drill |
| NFR UI/accessibility/theme | WP-03, WP-13 | component, accessibility, E2E |

## 7. Definition of Ready cho từng task

Một task chỉ bắt đầu khi:

- Dependency task đã hoàn thành.
- Input/output, actor và authorization rule đã rõ.
- Nếu thay API: OpenAPI được cập nhật trước hoặc cùng commit.
- Nếu thay DB: migration, constraint/index và rollback/recovery impact đã rõ.
- Test case positive, negative, authorization và tenant isolation đã được liệt kê trong `tests/`.

## 8. Definition of Done cho từng task

Một task chỉ hoàn thành khi:

- Code tuân thủ module boundary, không đưa business logic vào handler/UI component.
- Migration/query/generated artifacts đồng bộ và clean build thành công.
- API contract, validation, error mapping, permission và audit behavior đã triển khai.
- Test mới được đặt đúng dưới `tests/`; không có test case nằm cạnh production code.
- Unit/integration/component/E2E phù hợp đã pass; không dùng network/provider thật.
- Light/dark, loading/empty/error, keyboard và responsive behavior đã xem xét nếu có UI.
- Logging không chứa secret/PII; metrics cần thiết đã bổ sung nếu có background/external call.
- Tài liệu/runbook được cập nhật nếu thay đổi cách deploy hoặc vận hành.

## 9. Thứ tự commit/PR khuyến nghị

Để review và rollback dễ dàng, chia theo vertical slice nhỏ:

1. Contracts/ADR và scaffold.
2. Platform DB/HTTP/audit foundation.
3. Identity/session/tenant context.
4. Workspace settings/theme/app shell.
5. Job queue, email và file upload.
6. Client management.
7. Job/JD/competency/publishing.
8. Public application + candidate/talent pool.
9. Pipeline/timeline/terminal decisions.
10. Assessment builder/candidate submission/review.
11. Interview scheduling/scorecards.
12. AI adapter và từng AI use case riêng.
13. Global search.
14. Reporting/audit/data retention.
15. UX/accessibility hardening.
16. Security/performance/resilience.
17. Release/operations.

Mỗi PR phải chứa test trong `tests/` cho đúng slice và không gộp refactor không liên quan.
