# Audit WP-01/WP-02 trước khi bắt đầu WP-03

- **Ngày audit:** 2026-07-24
- **Docker image/runtime smoke cập nhật:** 2026-07-24
- **Branch:** `wbs-02-08-health-observability`
- **Commit được audit:** `7ac9543950732625c152c59790a5b502d028f981`
- **Phạm vi:** WBS-01.01 đến WBS-01.07 và WBS-02.01 đến WBS-02.08
- **Kết luận:** **NO-GO cho WP-03**

## 1. Kết luận điều hành

WP-01 và WP-02 đã có phần lớn scaffold, database primitive và cross-cutting
foundation cần thiết. Các gate hiện có đều chạy xanh, nhưng trạng thái đó chưa
đủ chứng minh hai work package hoàn thành:

- `make verify` trả mã `0`, nhưng suite security và performance bị **skip**;
- production chấp nhận nguyên cookie block key development đã commit;
- database chưa chạy migration vẫn trả readiness `200 ready`;
- panic sau khi handler đã ghi response có thể trả `200` cùng partial body;
- Actor/policy contract không biểu diễn đủ scope đã khóa trong glossary và
  authorization matrix;
- audit redaction có thể bị bypass bởi key metadata chung;
- operational logger không redact một field bị cấm rõ ràng;
- repository chưa có CI workflow và một số quality guardrail chưa bao phủ hết
  contract.

Vì WP-03 phụ thuộc WP-02 và sẽ triển khai session, tenant, membership cùng các
mutation có audit, các thiếu sót bên trên phải được xử lý trước khi mở
WBS-03.01. Không cần làm lại các phần đã đạt của WBS-01/WBS-02.

## 2. Nguồn và phương pháp audit

Audit đối chiếu theo thứ tự source-of-truth trong `AGENTS.md`:

1. `spec.md`;
2. ADR Accepted trong `docs/decisions/`;
3. domain glossary và authorization matrix;
4. OpenAPI/API conventions;
5. `implement-plan.md`;
6. code, tests và completion/traceability evidence.

Đã review:

- toàn bộ task/acceptance/completion record của WP-01 và WP-02;
- source platform, entrypoint, migration/query/generated code;
- local/Docker workflow, Make targets và architecture scripts;
- tests dưới `tests/` và
  `docs/architecture/requirements-traceability.md`.

Audit này chỉ ghi nhận kết quả và định nghĩa rework. Không sửa production code,
không đổi API/schema và không tự đánh dấu lại checkbox WBS.

## 3. Verification thực tế

| Kiểm tra | Kết quả | Ghi chú |
|---|---|---|
| `./scripts/check-architecture.sh` | PASS | `Architecture compliance checks passed.` |
| `make verify` | PASS có điều kiện | Lint, OpenAPI, migration/generated checks, build, unit, integration và Playwright runner smoke pass; security/performance skip. Compose stack đã bị skip trong lần chạy lệnh này; Docker image/runtime được smoke riêng sau đó như các dòng bên dưới. |
| `go test -race -count=1 -buildvcs=false ./tests/backend/unit/... ./tests/backend/integration/...` | PASS | Unit và integration đều pass với race detector. |
| `./scripts/check-migrations.sh` | PASS | Migration ordering pass. |
| `./scripts/check-generated.sh` | PASS | Generated sqlc code hiện tại không stale. |
| `docker compose -f docker-compose.yml config --quiet` | PASS | Chạy ngoài sandbox; xác nhận cú pháp Compose, không xác nhận lifecycle hoặc provider env contract. |
| `sg docker -c 'docker info'` | PASS | Session hiện tại cần nhận group `docker` qua subshell; Docker Engine 29.3.1 phản hồi bình thường. |
| `docker build --target runtime --tag recruitment-automation:audit-wp01-wp02-7ac9543 .` | PASS | Build đầy đủ frontend, API, worker và admin; image ID `sha256:e918f0b19f5aeabb4d731c7bd98d960b52c289d880c75d364055adf17730ad2e`, size 45,672,299 bytes. Builder báo lại 3 moderate npm advisories đã biết; không có Node dependency được copy vào runtime image. |
| Runtime image inspect/file smoke | PASS | Image là Linux/amd64, `USER app`, `ENTRYPOINT ["/app/api"]`, `WORKDIR /app`; container chạy `uid=999(app)`, có executable `/app/api`, `/app/worker`, `/app/admin` và frontend `web/dist/index.html`. |
| Container admin/worker smoke | PASS | Admin trong image apply `00001` và `00002`, status xác nhận cả hai applied; worker với synthetic development config exit `0`. |
| Container API smoke | PASS | Chạy bằng read-only rootfs, `/tmp` tmpfs và `no-new-privileges`; `/api/v1/health/live` và `/api/v1/health/ready` đều trả `200` sau khi migrate DB. |
| `make test-security` | SKIP, exit `0` | `tests/security` chưa có executable test. |
| `make test-performance` | SKIP, exit `0` | `tests/performance` chưa có executable test. |

Ba negative reproduction quan trọng:

1. Chạy `cmd/worker` với `APP_MODE=production`, production hash key hợp lệ và
   nguyên `APP_COOKIE_BLOCK_KEY=local-development-block-key-32!!` từ
   `.env.example` cho kết quả **exit `0`**; expected là non-zero.
2. Khởi động API với SQLite file mới, chưa migrate:
   `/api/v1/health/ready` trả **HTTP `200`** và
   `{"status":"ready","checks":{"database":"ok"},...}`. Ngay sau đó
   `admin migrate status` báo cả `00001` và `00002` là `pending`.
3. Handler ghi status `200` và `partial-sensitive-body`, sau đó panic. Router
   trả **HTTP `200`** với body gồm cả partial body và canonical error envelope;
   runtime báo `superfluous response.WriteHeader`. Test reproduction tạm đã
   được xóa sau khi chạy.

Các reproduction chỉ dùng dữ liệu synthetic trong `/tmp`.

## 4. Trạng thái theo WBS

| WBS | Trạng thái audit | Nhận xét |
|---|---|---|
| 01.01 — Go workspace | PASS | Module/entrypoint, dependency/tool pin và build contract hiện diện; test scaffold pass. |
| 01.02 — React application | PASS | React/TypeScript/Vite stack, strict config, alias và dependency lock hiện diện; lint/typecheck/build pass. |
| 01.03 — Design system | PASS | Semantic tokens, required primitives, shadcn và Lucide-only contract hiện diện; test pass. |
| 01.04 — Test root | PASS phần scaffold | Centralized tree, configs, harness/fakes đúng vị trí. Việc relevant security suite chưa executable được xử lý ở rework R-07. |
| 01.05 — Commands | PARTIAL | Target đầy đủ và exit code hoạt động, nhưng `test-security`/`test-performance` có thể trả xanh bằng skip. |
| 01.06 — Quality gates | PARTIAL | Gate hiện tại pass nhưng thiếu CI và có blind spot ở gofmt/test-location. |
| 01.07 — Local environment | PARTIAL/FAIL acceptance | Docker runtime image build, non-root/read-only execution, packaged binaries/frontend và health smoke đã pass. Task vẫn chưa đạt vì clean Compose start không migrate DB và provider env chưa được forward đầy đủ. |
| 02.01 — Configuration | FAIL | Production guard bỏ lọt development cookie block key; completion claim về Compose env contract chưa đúng. |
| 02.02 — Database runtime | PASS | WAL, foreign keys, busy timeout, single connection, transaction, health và close đúng phạm vi. |
| 02.03 — Migration baseline | PASS phần core, PARTIAL lifecycle | Runner, version table, CLI forward-only, rollback và runbook pass; startup/Compose không bảo đảm migration chạy trước application. |
| 02.04 — ID, clock, concurrency | PASS | UUIDv4, UTC clock, injectable transaction và metadata/version convention đúng phạm vi. |
| 02.05 — HTTP middleware | FAIL | Các case hiện có pass, nhưng write-then-panic phá status/error envelope và có thể lộ partial body. |
| 02.06 — ActorContext/policy | FAIL contract | Staff policy primitive đúng; canonical candidate/system/anonymous scope chưa được biểu diễn/enforce. |
| 02.07 — Audit core | FAIL privacy acceptance | Append-only, insert-only và same-transaction behavior pass; redaction contract có bypass. |
| 02.08 — Health/observability | FAIL readiness/privacy acceptance | Health routes, DB isolation, metrics và structured logging core pass; readiness bỏ qua schema version và logger bỏ lọt field cấm. |

## 5. Rework bắt buộc trước WP-03

### R-01 — Production bỏ lọt development cookie block key

**Mức độ:** Cao  
**WBS ảnh hưởng:** 02.01, 01.07

Nguồn yêu cầu:

- `implement-plan.md:261-264`: production phải fail fast khi secret thiếu hoặc
  không an toàn;
- `spec.md:268`: secret chỉ đến từ environment/secret store;
- traceability `docs/architecture/requirements-traceability.md:50,113`.

Bằng chứng:

- `.env.example:21-22` công khai hai development key;
- `internal/platform/config/config.go:242-249,498-503` chỉ nhận diện
  `local-development-only` hoặc `local-dev-`;
- block key thật là `local-development-block-key-32!!`, đủ 32 byte và không
  khớp hai pattern;
- `tests/backend/unit/config_test.go:94-117` dùng một block key khác nên không
  bắt regression;
- process reproduction ở production exit `0`.

Rework tối thiểu:

- không cho production sử dụng fallback/public placeholder cookie key;
- chặn chính xác mọi local placeholder được phân phối trong repository;
- giữ error redacted, không in secret value;
- thêm test dưới `tests/` cho exact `.env.example` value, biến bị thiếu và exit
  behavior của API/worker/admin.

Acceptance:

- exact development hash hoặc block key làm cả ba entrypoint exit non-zero ở
  production;
- production key hợp lệ vẫn load thành công;
- config tests, process tests, architecture gate và `make verify` pass.

**Remediation status (2026-07-24): RESOLVED**

- production validation khóa explicit cả hai placeholder trong `.env.example`
  và Compose, đồng thời tiếp tục chặn pattern local-only;
- `NFR-CONFIG-007` bao phủ exact hash, exact block, missing keys, valid
  production keys và error redaction;
- `SEC-CONFIG-001` build/chạy API, worker và admin, xác nhận cả ba exit non-zero
  cho exact hash, exact block và missing keys mà không leak value;
- `NFR-LOCAL-008` giữ placeholder `.env.example` và Compose đồng nhất;
- config/process/security tests, backend race tests, Compose config,
  architecture gate và authoritative `make verify` đều pass.

### R-02 — Migration-before-startup và readiness không bảo đảm schema usable

**Mức độ:** Cao  
**WBS ảnh hưởng:** 01.07, 02.03, 02.08

Nguồn yêu cầu:

- `spec.md:396` và ADR-0002 `docs/decisions/0002-sqlite-persistence.md:14`:
  migration có version, chạy tách trước application startup;
- `docs/operations/database-migrations.md:9-12,33-43`: migrate cùng volume
  trước khi start API;
- OpenAPI `api/openapi.yaml:138-147`: readiness cho biết API có thể phục vụ
  traffic.

Bằng chứng:

- `docker-compose.yml:3-35` start thẳng runtime image có entrypoint `/app/api`;
- Compose quick start `README.md:41-49` chỉ gọi `make compose-up`;
- native quick start `README.md:13-20` cũng không migrate/start API;
- API `cmd/api/main.go:47-81` chỉ mở SQLite và đăng ký health;
- database health `internal/platform/database/runtime.go:78-92` chỉ `Ping` và
  `SELECT 1`;
- fresh DB reproduction trả ready trong khi hai migration còn pending.

Rework tối thiểu:

- tiếp tục giữ migration là admin step riêng; không auto-migrate âm thầm trong
  API;
- cung cấp native/Compose sequence bảo đảm admin migration thành công trước khi
  API start, hoặc làm startup fail rõ ràng nếu schema chưa đúng;
- readiness phải trả not-ready khi schema version thiếu/behind/broken;
- cập nhật README/Compose và test clean DB/migrated DB.

Acceptance:

- DB mới chưa migrate không thể được quảng bá là ready;
- migration failure ngăn API được xem là sẵn sàng;
- migrated current schema trả ready;
- clean Compose/native workflow chạy theo đúng thứ tự và dùng cùng DB volume;
- OpenAPI, runbook, tests và traceability đồng bộ.

**Remediation status (2026-07-24): RESOLVED**

- API inject `SchemaReadinessChecker` với chính embedded migration set và không
  gọi migration; fresh/behind, ahead hoặc malformed history trả readiness
  `503`, current schema trả `200`;
- failed-migration regression xác nhận schema không thể trở thành ready;
- native `make dev` chạy admin migration trước API/frontend;
- Compose dùng one-shot `migrate` service và cùng `app_data` volume/DB path;
  `api` phụ thuộc `service_completed_successfully`;
- clean native binary smoke pass (`503` trước migrate, `200` sau migrate);
- clean Compose smoke pass với migrate exit `0`, API readiness `200` và cả hai
  embedded versions applied; failure smoke làm migrate exit `1` và API giữ
  trạng thái `Created`, không chạy;
- `NFR-HEALTH-004`, `NFR-MIGRATION-005/006`, `NFR-LOCAL-009`, OpenAPI,
  runbook và traceability đã đồng bộ; architecture gate, backend race tests và
  authoritative `make verify` pass.

### R-03 — Panic sau partial write trả sai status và có thể lộ body

**Mức độ:** Cao  
**WBS ảnh hưởng:** 02.05

Nguồn yêu cầu:

- `implement-plan.md:277-280`: recovery và canonical redacted error envelope;
- API conventions yêu cầu error status/envelope nhất quán và không leak nội bộ.

Bằng chứng:

- middleware order tại `internal/platform/httpx/router.go:47-55` đặt timeout
  buffering ngoài recovery;
- recovery `internal/platform/httpx/middleware.go:63-74` cố gọi `WriteError`
  sau khi handler có thể đã ghi response;
- test hiện tại `tests/backend/integration/http_middleware_test.go:57-94` chỉ
  panic trước mọi write;
- reproduction thực tế trả status `200`, partial body và JSON
  `internal_error` nối tiếp.

Rework tối thiểu:

- làm response commit-safe/buffered để panic chưa bao giờ trả partial success;
- bảo toàn request ID, access log/metrics và redacted `500 internal_error`;
- thêm regression test write-header, write-body rồi panic.

Acceptance:

- reproduction trả đúng `500`, chỉ một JSON envelope hợp lệ;
- partial/sensitive body không xuất hiện;
- không có duplicate/superfluous `WriteHeader`;
- timeout và panic tests pass lặp lại với race detector.

**Remediation status (2026-07-24): RESOLVED**

- recovery boundary buffer toàn bộ handler status/header/body và chỉ commit khi
  handler hoàn tất; buffer không expose flush/hijack/unwrap để bypass;
- panic bỏ buffer rồi ghi trực tiếp một redacted `500 internal_error` envelope
  qua outer writer;
- `NFR-HTTP-008` tái hiện write `200` + sensitive header/body rồi panic, xác
  nhận đúng một `WriteHeader(500)`, đúng một JSON value, không partial leak,
  request ID/log/metrics đều phản ánh final `500`;
- targeted panic/timeout suite và full middleware suite pass lặp lại với race
  detector; architecture gate và authoritative `make verify` pass.

### R-04 — Actor/policy contract thiếu canonical scope

**Mức độ:** Cao, cần giải quyết contract trước code  
**WBS ảnh hưởng:** 02.06, 02.07

Nguồn chuẩn cao hơn implementation plan:

- glossary `docs/architecture/domain-glossary.md:19,32,197` định nghĩa actor
  gồm staff/candidate/system/anonymous và magic purpose cụ thể;
- authorization matrix
  `docs/architecture/authorization-matrix.md:9-18,101-107` giới hạn candidate
  theo resource/purpose, system theo operation/tenant/resource và anonymous
  theo public resource;
- deny-by-default là yêu cầu backend.

Bằng chứng:

- `internal/platform/auth/actor.go:12-16` chỉ có staff/candidate/system;
- `actor.go:98-102` ghi rõ candidate purpose/resource scope bị defer;
- `actor.go:140-147` tạo candidate/system context chỉ bằng actor ID + tenant;
- `internal/platform/auth/policy.go` không có primitive enforce
  candidate-purpose/resource, system-operation/resource hoặc public scope;
- `db/migrations/00002_audit_events.sql:5-6` loại `anonymous` và bắt buộc
  actor ID.

Đây là xung đột tài liệu/code, không được tự chọn cách sửa. Trước hết phải chốt
contract: scope nằm trong immutable `ActorContext` hay một immutable
authorization-scope object bắt buộc đi cùng nó. Sau đó mới sửa code/schema.
Migration `00002` đã tồn tại nên nếu cần đổi schema phải thêm forward migration,
không sửa lịch sử.

Acceptance:

- governing docs, auth contract, audit representation và traceability thống
  nhất;
- wrong candidate purpose/resource, wrong system operation/resource và public
  action ngoài scope đều deny;
- out-of-scope tenant/resource vẫn trả `404`, in-scope thiếu action trả `403`;
- tests có candidate/system/public negative matrix dưới relevant security suite.

**Remediation status (2026-07-24): RESOLVED**

- ADR-0007 khóa scope bất biến bắt buộc trong ActorContext: candidate theo
  purpose/resource, system theo operation/resource và anonymous theo public
  action/published job; constructor không còn tạo được non-staff actor thiếu
  scope;
- policy kiểm tenant/resource trước action, giữ đúng `404` ngoài scope và `403`
  khi resource trong scope nhưng purpose/operation/action không được cấp;
- forward migration `00003` giữ dữ liệu audit hiện hữu, thêm actor
  `anonymous` với `actor_id=NULL` và tiếp tục bắt buộc ID cho actor có danh
  tính; append-only trigger được phục hồi;
- `SEC-AUTHZ-003`, `SEC-AUTHZ-004`, `SEC-PUBLIC-001`, `SEC-AUDIT-002` và
  `NFR-MIGRATION-007` bao phủ negative matrix, audit constraint và upgrade.
  Security/race suites, architecture gate và authoritative `make verify` pass.

### R-05 — Audit metadata redaction có thể bị bypass

**Mức độ:** Cao  
**WBS ảnh hưởng:** 02.07

Nguồn yêu cầu:

- `implement-plan.md:285-288`: sensitive fields phải được redact;
- glossary `docs/architecture/domain-glossary.md:183-185`: audit metadata đã
  redact;
- FR-13 và privacy rules không cho lưu secret/PII không cần thiết.

Bằng chứng:

- `internal/audit/event.go:9-15` nhận `Changes map[string]any` không có
  allowlist/type contract;
- `internal/audit/redaction.go:59-95` chỉ quyết định theo tên key;
- dữ liệu nhạy cảm dưới key chung như `before`, `after`, `value`, `payload` hoặc
  camelCase như `rawSearchQuery` không bị loại;
- tests chỉ dùng các canonical sensitive key đã biết.

Rework tối thiểu:

- thay generic unrestricted metadata bằng typed/allowlisted safe audit changes,
  hoặc validation contract có thể chứng minh không nhận raw PII/secret;
- giới hạn kích thước và từ chối shape không được phép thay vì tin caller;
- thêm bypass tests cho nested list/map, generic key và naming variants.

Acceptance:

- raw email, token, CV/answer/AI context/search query/file binary không thể được
  persist dù nằm dưới key không chuẩn;
- canonical non-sensitive change vẫn được lưu;
- commit/rollback và append-only tests tiếp tục pass với race detector.

**Remediation status (2026-07-24): RESOLVED**

- ADR-0008 thay `Changes map[string]any` bằng opaque `audit.Changes`; exact
  allowlist chỉ nhận canonical state transition hoặc tên field đã thay đổi mà
  không nhận value;
- generic key, naming variant, nested list/map, non-canonical transition,
  duplicate/non-JSON metadata và document vượt 4 KiB bị reject trước writer;
  validation error không echo raw value;
- `SEC-AUDIT-003` bao phủ raw email, token, CV, assessment answer, AI context,
  raw search query và file binary dưới các bypass shape; `FR13-UNIT-002` và
  `FR13-INT-001` xác nhận canonical transition/value-free marker vẫn persist;
- commit/rollback, append-only, anonymous actor audit và migration regression
  tiếp tục pass với race detector; security/architecture gates và
  authoritative `make verify` pass.

### R-06 — Operational log redaction chưa bao phủ field bị cấm

**Mức độ:** Cao về privacy foundation  
**WBS ảnh hưởng:** 02.08

Nguồn yêu cầu:

- `spec.md:271` và compliance checklist
  `docs/architecture/compliance-checklist.md:56-60`;
- `AGENTS.md` cấm log raw search query, token, CV, answer và AI context;
- completion WBS-02.08 tuyên bố sensitive-key redaction.

Bằng chứng:

- `internal/platform/logging/logger.go:55-65` chỉ special-case chính xác
  `search_query`; `raw_search_query` được tách thành `raw`, `search`, `query`
  và không part nào bị coi sensitive;
- generic `error` attribute được pass-through; entrypoint log error trực tiếp,
  nên chưa có contract bắt caller chỉ đưa safe error;
- logger test hiện tại không bao phủ `raw_search_query` và safe-error boundary.

Rework tối thiểu:

- đồng bộ danh sách/normalization sensitive field giữa operational log và audit;
- định nghĩa safe-error logging boundary để lỗi SQL/provider/user input không
  thể mang PII/secret vào log;
- thêm table-driven tests cho toàn bộ forbidden field/naming variants và group.

Acceptance:

- raw search query và các sensitive class bắt buộc đều thành `[REDACTED]`;
- operational errors hữu ích nhưng không chứa SQL, provider payload hay PII;
- logger/access-log tests và race tests pass.

### R-07 — CI, relevant security suite và quality guardrail chưa đạt contract

**Mức độ:** Cao cho CI; Trung bình cho runner/guardrail  
**WBS ảnh hưởng:** 01.04, 01.05, 01.06 và cross-cutting WP-02

Nguồn yêu cầu:

- `spec.md:424,437-441`: CI chạy lint/typecheck/unit/integration/build/migration
  và từng suite độc lập;
- `implement-plan.md:129-137,253`: command/test runner và clean-checkout smoke;
- ADR-0006 `docs/decisions/0006-centralized-test-layout.md:12-17,33-37`;
- compliance merge gate yêu cầu relevant security suite pass.

Bằng chứng:

- `.github/` chỉ có `pull_request_template.md`, không có workflow;
- `Makefile:80-92` trả success khi security/performance không có executable
  testcase;
- WP-02 đã có test mang `SEC-*`, nhưng chúng nằm trong unit/integration và
  `make test-security` vẫn skip;
- gofmt gate `Makefile:41-46` chỉ scan `cmd internal tests`, bỏ Go code dưới
  `db/`;
- test-location gate `scripts/check-architecture.sh:44-55` không bắt
  `.test/.spec.js`, `.mjs` hoặc `.jsx`;
- `tests/backend/integration/actor_middleware_test.go:121-125` có một testcase
  không gắn requirement ID.

Rework tối thiểu:

- thêm CI workflow chạy authoritative gate và các suite cần tách, lưu artifact
  theo plan;
- làm `make test-security` thực sự chạy các security cases đã thuộc WP-02;
- performance có thể tiếp tục defer đến owning WP, nhưng phải ghi rõ là
  **not-run**, không dùng skip làm bằng chứng pass;
- mở rộng gofmt/test-location guardrail và thêm negative tests;
- bổ sung requirement ID còn thiếu và cập nhật traceability.

Acceptance:

- CI chạy được từ clean checkout và fail khi một gate/suite fail;
- relevant security suite chạy ít nhất một executable case, không skip;
- test misplaced dạng JS/MJS/JSX và Go code chưa gofmt dưới `db/` làm gate fail;
- `make verify` pass mà không che relevant skip.

### R-08 — Compose không forward đầy đủ typed provider configuration

**Mức độ:** Trung bình  
**WBS ảnh hưởng:** 01.07, 02.01

Bằng chứng:

- `.env.example:14-18,25-33` khai báo S3 endpoint/bucket/region/access/secret,
  SMTP host/port/user/password và AI base URL/API key;
- `docker-compose.yml:9-26` chỉ forward storage driver/path, SMTP
  enabled/TLS và AI enabled;
- khi bật provider qua `.env`, container không nhận required values và config
  validation fail;
- `docker compose config --quiet` chỉ chứng minh YAML hợp lệ, không chứng minh
  env contract đồng bộ như completion record WBS-02.01 tuyên bố.

Rework tối thiểu:

- forward toàn bộ typed provider variables cần thiết hoặc tài liệu hóa một
  deployment secret mechanism khác thực sự được Compose dùng;
- không đưa secret thật/default secret vào repository hoặc rendered test
  artifact;
- thêm static/Compose contract tests với synthetic values.

Acceptance:

- bật từng S3/SMTP/AI configuration bằng `.env` truyền đúng required setting
  vào container config;
- disabled providers vẫn không yêu cầu credentials;
- config/Compose tests và secret scanning pass.

## 6. Nợ bằng chứng và hardening không chặn WP-03

Các mục này không thay đổi kết luận rework bên trên, nhưng không được ghi là đã
verify khi chưa có evidence:

- Docker image build và manual runtime smoke đã pass. Compose lifecycle chưa
  được coi là pass end-to-end: smoke dùng volume audit cô lập và chủ động chạy
  admin migration trước API, trong khi quick start hiện tại vẫn thiếu chính
  bước đó như R-02 mô tả.
- Playwright hiện chỉ chứng minh centralized runner resolve đúng
  `tests/e2e`; chưa phải staging-like product journey. Điều này phù hợp giai
  đoạn scaffold, nhưng không phải evidence cho milestone E2E sau này.
- Performance suite chưa có workload đại diện; được phép defer đến owning WP,
  nhưng trạng thái hiện tại là **not run**, không phải pass.
- API graceful shutdown có code path nhưng chưa có automated binary/SIGTERM
  regression.
- Request-ID generator failure dùng hằng
  `request-id-generation-failed` (`internal/platform/httpx/request.go:35-42`);
  nhiều failure đồng thời sẽ mất tính correlation. Nên harden cùng HTTP rework.
- Audit schema hiện dựa nhiều vào writer để tạo UUID/UTC/valid JSON; có thể cân
  nhắc DB constraints khi thêm forward migration, nhưng không sửa migration đã
  áp dụng.

## 7. Phần đã đạt và không cần làm lại

Không mở rộng rework sang các phần sau nếu regression tests vẫn pass:

- Go/React workspace, pinned dependency/tooling và centralized test layout;
- design tokens, shadcn primitives, Lucide-only dependency;
- SQLite WAL, foreign keys, busy timeout, single-connection writer,
  transaction commit/rollback và graceful close;
- embedded forward-only migration runner, status/rollback semantics và
  migration backup/recovery runbook;
- UUIDv4, UTC clock, injectable transaction boundary và version metadata;
- request ID happy path, CORS allowlist, body limit, security headers, timeout
  envelope và known/unknown error mapping;
- staff role/tenant/assignment/capability policy behavior đã test;
- audit insert-only sqlc repository, same-transaction commit/rollback và
  triggers chặn update/delete;
- liveness/readiness route shape, DB-only health dependency, metrics registry,
  masked tenant access-log context và basic structured logger behavior.

## 8. Gate đóng rework

Chỉ chuyển sang WBS-03 khi:

1. R-01 đến R-08 có code/docs/tests/traceability tương ứng và acceptance riêng
   pass;
2. không còn unresolved finding mức Cao về security/privacy;
3. `./scripts/check-architecture.sh`, `make verify` và backend race tests pass;
4. relevant security suite chạy thật, không skip;
5. production config negative process tests pass;
6. fresh-unmigrated DB không trả ready và migrated DB trả ready;
7. write-then-panic chỉ trả redacted canonical `500`;
8. CI có một clean-checkout run xanh;
9. completion record/checkbox của WBS bị ảnh hưởng chỉ được xác nhận lại sau
   các gate trên.

Docker image/runtime evidence debt đã được đóng bằng smoke bổ sung. Kết luận
NO-GO không đổi vì Compose migration sequence và các finding R-01 đến R-08 vẫn
chưa được rework.
