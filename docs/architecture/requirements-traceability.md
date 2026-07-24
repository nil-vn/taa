# Requirements Traceability Matrix

**Status:** Accepted baseline for MVP  
**Requirement source:** `spec.md`  
**Authorization source:** `docs/architecture/authorization-matrix.md`  
**Last updated:** 2026-07-24

Ma trận này là cầu nối giữa yêu cầu sản phẩm và implementation. Endpoint bên dưới là contract dự kiến; schema chi tiết được hoàn thiện trong work package tương ứng nhưng không được đổi security class hoặc domain meaning nếu chưa cập nhật tài liệu nguồn.

## 1. Security class

| Code | Ý nghĩa |
|---|---|
| PUB | Anonymous public; rate-limit và chỉ trả dữ liệu public-safe |
| SES-R | Staff cookie session, read; tenant + role/assignment scoped |
| SES-W | Staff cookie session, mutation; tenant + role/assignment + CSRF |
| OWN | Owner-only mutation |
| ADM | Owner/Admin |
| MAG | Candidate bearer magic token, đúng purpose/resource/expiry |
| SYS | Background worker/internal admin command, không public |

## 2. Functional requirement matrix

| ID | Capability/acceptance chính | Module/WP | Planned API groups | Data chính | Security | Test IDs/suites |
|---|---|---|---|---|---|---|
| FR-01 | Workspace, membership, invitations, settings, branding, user theme; Owner invariant và tenant isolation | Identity, Tenant / WP-03 | `/auth/*`, `/invitations`, `/memberships`, `/workspace/settings`, `/users/me/preferences` | `users`, `tenants`, `tenant_settings`, `memberships`, `invitations`, `sessions`, `user_preferences`, `audit_events` | SES-R, SES-W, ADM, OWN | `FR01-UNIT-*`, `FR01-INT-*`, `FR01-COMP-*`, `FR01-E2E-*`, `SEC-TENANT-*` |
| FR-02 | CRUD client/contact, assignments, scoped filters | Client / WP-05 | `/clients`, `/clients/{id}`, `/clients/{id}/contacts`, `/assignments` | `clients`, `client_contacts`, `assignments`, `audit_events` | SES-R, SES-W, ADM | `FR02-UNIT-*`, `FR02-INT-*`, `FR02-COMP-*`, `SEC-IDOR-*` |
| FR-03 | Job state machine, versioned/approved JD, competencies, pipeline | Recruitment / WP-06 | `/jobs`, `/jobs/{id}/description-versions`, `/jobs/{id}/competencies`, `/jobs/{id}/pipeline`, `/jobs/{id}/publish` | `jobs`, `job_description_versions`, `competencies`, `pipeline_stages`, `application_form_fields` | SES-R, SES-W | `FR03-UNIT-*`, `FR03-INT-*`, `FR03-E2E-*` |
| FR-04 | Public job/career page, configurable application form, consent, spam/rate-limit | Recruitment, File / WP-06–07 | `/public/jobs/{slug}`, `/public/jobs/{slug}/applications`, `/public/uploads` | `jobs`, `tenant_settings`, `application_form_fields`, `candidates`, `applications`, `application_answers`, `file_assets` | PUB | `FR04-INT-*`, `FR04-E2E-*`, `SEC-PUBLIC-*`, `PERF-PUBLIC-*` |
| FR-05 | Candidate/talent pool, tags/files/history, duplicate suggestion, data requests | Recruitment, File / WP-07, WP-12 | `/candidates`, `/candidates/{id}`, `/candidates/{id}/files`, `/candidates/{id}/data-requests` | `candidates`, `candidate_contacts`, `candidate_tags`, `applications`, `file_assets`, `data_requests` | SES-R, SES-W, MAG | `FR05-UNIT-*`, `FR05-INT-*`, `FR05-COMP-*`, `SEC-PII-*` |
| FR-06 | Application stage/status, transition, owner, version conflict, bulk actions, timeline | Recruitment / WP-07 | `/applications`, `/applications/{id}`, `/applications/{id}/transitions`, `/applications/{id}/events`, `/applications/bulk-actions` | `applications`, `pipeline_stages`, `application_events`, `assignments`, `audit_events` | SES-R, SES-W, MAG | `FR06-UNIT-*`, `FR06-INT-*`, `FR06-E2E-*`, `SEC-TENANT-*` |
| FR-07 | Assessment/question types, invitation, autosave, submit, scoring/review, immutable version | Assessment / WP-08 | `/assessments`, `/assessments/{id}/versions`, `/assessment-invitations`, `/candidate/assessments/{id}`, `/submissions`, `/submissions/{id}/reviews` | `assessments`, `assessment_versions`, `questions`, `question_options`, `assessment_invitations`, `attempts`, `submissions`, `answers`, `reviews` | SES-R, SES-W, MAG | `FR07-UNIT-*`, `FR07-INT-*`, `FR07-COMP-*`, `FR07-E2E-*`, `SEC-ASSESS-*` |
| FR-08 | Schedule/reschedule/cancel, UTC/timezone, overlap warning, external meeting link, reminders | Interview, Notification / WP-09 | `/interviews`, `/interviews/{id}`, `/interviews/{id}/reschedule`, `/interviews/{id}/cancel` | `interviews`, `interview_participants`, `notifications`, `jobs` | SES-R, SES-W, MAG | `FR08-UNIT-*`, `FR08-INT-*`, `FR08-E2E-*` |
| FR-09 | Scorecard template, immutable revisions, recommendation, aggregate/disagreement | Interview / WP-09 | `/scorecard-templates`, `/scorecards`, `/scorecards/{id}/submit`, `/applications/{id}/evaluation-summary` | `scorecard_templates`, `scorecards`, `scorecard_revisions`, `decisions`, `competencies` | SES-R, SES-W | `FR09-UNIT-*`, `FR09-INT-*`, `FR09-COMP-*`, `FR09-E2E-*` |
| FR-10 | AI suggestions, structured artifact, provenance, redaction, human review, no automatic decision | AI / WP-10 | `/ai-artifacts`, `/ai-artifacts/{id}`, `/ai-artifacts/{id}/review`, domain `/ai-suggestions` actions | `ai_artifacts`, `prompt_versions`, source references, `jobs` | SES-R, SES-W, SYS | `FR10-UNIT-*`, `FR10-INT-*`, `FR10-E2E-*`, `SEC-AI-*` |
| FR-11 | Tenant templates, preview, enqueue/retry/idempotent delivery, no token/PII logs | Notification / WP-04 + feature WP | `/notification-templates`, `/notification-templates/{id}/preview`, `/notifications` | `notification_templates`, `notifications`, `jobs`, `outbox_events`, `tenant_settings` | ADM, SES-R, SYS | `FR11-UNIT-*`, `FR11-INT-*`, `FR11-E2E-*` |
| FR-12 | Dashboard metrics, scoped filters, CSV export and audit | Reporting / WP-12 | `/reports/summary`, `/reports/pipeline`, `/reports/exports`, `/files/{id}/download` | Recruitment read models/queries, `file_assets`, `jobs`, `audit_events` | SES-R, SES-W, SYS | `FR12-UNIT-*`, `FR12-INT-*`, `FR12-E2E-*`, `PERF-REPORT-*`, `SEC-EXPORT-*` |
| FR-13 | Append-only audit, retention, soft/hard delete, candidate data request | Audit, Reporting/Data Governance / WP-02, WP-12 | `/audit-events`, `/workspace/retention-settings`, `/data-requests`, admin job commands | `audit_events`, `retention_settings`, `data_requests`, domain `deleted_at`, `jobs` | ADM, OWN, MAG, SYS | `FR13-UNIT-*`, `FR13-INT-*`, `FR13-E2E-*`, `SEC-AUDIT-*` |
| FR-14 | Global command search, tenant/permission scoped, keyboard UX, SQLite abstraction | Search / WP-11 | `/search?q=&types=&limit=` | Search indexes/FTS or normalized columns over clients/jobs/candidates/applications | SES-R | `FR14-UNIT-*`, `FR14-INT-*`, `FR14-COMP-*`, `FR14-E2E-*`, `PERF-SEARCH-*`, `SEC-SEARCH-*` |

## 3. Non-functional traceability

| NFR | Implementation owner | Verification |
|---|---|---|
| Tenant isolation/RBAC | Platform policy + every domain repository | `tests/security/tenant_isolation`, IDOR matrix for every resource endpoint |
| Cookie/session/CSRF | Identity + HTTP middleware | Session fixation, cookie flags, CSRF and deactivate-member tests |
| Magic token | Identity/Recruitment/Assessment | Purpose, expiry, revoke, replay and wrong-resource tests |
| File security | FileAsset | MIME spoof, traversal, size, quarantine, scanner, signed URL and ownership tests |
| AI privacy/safety | AI | Redaction, context isolation, protected-attribute guard and no-auto-decision tests |
| Secret/config safety | Platform config | Typed environment validation, conditional provider requirements, redacted errors and production fail-fast tests |
| Public ID and UTC time | Platform ID/clock | `tests/backend/unit/platform_primitives_test.go`: `NFR-PRIMITIVES-001`, `NFR-PRIMITIVES-002` |
| Optimistic concurrency primitives | Platform persistence/database | `tests/backend/unit/platform_primitives_test.go`: `NFR-CONCURRENCY-001`; `tests/backend/integration/database_runtime_test.go`: `NFR-CONCURRENCY-002` |
| HTTP transport safety | Platform HTTP | `tests/backend/integration/http_middleware_test.go`: `NFR-HTTP-001` đến `NFR-HTTP-008` (request ID, atomic redacted recovery/logs, body limit, CORS, security headers, timeout, error envelope) |
| p95 read API < 500 ms | Platform + query owners | `tests/performance` on representative seed dataset; AI/email/file excluded |
| SQLite single writer | Platform database | `tests/backend/integration/database_runtime_test.go`: `NFR-DATABASE-001` đến `NFR-DATABASE-005` (WAL/foreign keys/busy timeout, connection limit, commit/rollback, contention, health/close) |
| Versioned database migration | Platform database + Admin | `tests/backend/integration/migration_test.go`: `NFR-MIGRATION-001` đến `NFR-MIGRATION-003`; `tests/frontend/unit/migration-packaging.test.mjs`: `NFR-MIGRATION-004` |
| Job idempotency/retry | Platform Jobs | Crash/lease/retry/dead-letter/duplicate-delivery integration tests |
| RPO 24h/RTO 4h | Operations | Automated backup verification and scheduled restore drill |
| Accessibility WCAG 2.1 AA core flows | Frontend | Component accessibility, keyboard E2E, contrast/manual audit |
| Light/dark/system + branding | Tenant/Frontend | Theme precedence, first-paint, contrast and cross-tenant branding tests |
| Observability | Platform | `tests/backend/unit/observability_test.go`: `NFR-OBSERVABILITY-001` đến `NFR-OBSERVABILITY-003`; `tests/backend/integration/health_observability_test.go`: `NFR-HEALTH-001` đến `NFR-HEALTH-003`, `NFR-OBSERVABILITY-004`; `tests/backend/integration/actor_middleware_test.go`: `NFR-OBSERVABILITY-005` |

## 4. Endpoint ownership and contract completion gate

| Endpoint group | Owning WP | Contract considered complete when |
|---|---|---|
| Health/common components | WP-00/WP-02 | OpenAPI validates; liveness/readiness behavior implemented |
| Auth/workspace/preferences | WP-03 | Schemas, errors, CSRF and authorization examples finalized |
| Files/notifications | WP-04 | Upload lifecycle, signed download and async status finalized |
| Clients/assignments | WP-05 | CRUD/filter/page/version and assignment policy finalized |
| Jobs/public jobs | WP-06 | State actions, versions, public-safe projections finalized |
| Candidates/applications | WP-07 | Magic access, transition/version/bulk behavior finalized |
| Assessments/submissions | WP-08 | Version snapshot, timer/autosave/submit/review finalized |
| Interviews/scorecards | WP-09 | Schedule actions, participant scope/revisions finalized |
| AI | WP-10 | Async artifact/review/failure schemas finalized |
| Search | WP-11 | Result union, permission behavior/query limits finalized |
| Reports/audit/data requests | WP-12 | Metric/export/retention contracts finalized |

## 5. Test location and ID rules

Toàn bộ test nằm dưới `tests/`:

- `tests/backend/unit`: `FRxx-UNIT-nnn`.
- `tests/backend/integration`: `FRxx-INT-nnn`.
- `tests/frontend/unit` và `tests/frontend/component`: `FRxx-FE-nnn` / `FRxx-COMP-nnn`.
- `tests/e2e`: `FRxx-E2E-nnn`.
- `tests/security`: `SEC-<AREA>-nnn`.
- `tests/performance`: `PERF-<AREA>-nnn`.

Mỗi test case phải ghi requirement ID trong tên hoặc metadata. Traceability matrix được cập nhật từ planned ID sang đường dẫn test thật khi work package hoàn thành.

## 6. Change control

Một thay đổi requirement chỉ được coi là đồng bộ khi cập nhật tối thiểu:

1. `spec.md`.
2. Domain glossary hoặc authorization matrix nếu ảnh hưởng thuật ngữ/quyền.
3. Dòng FR/NFR trong tài liệu này.
4. OpenAPI nếu ảnh hưởng contract.
5. WBS/task và test cases liên quan.

## 7. Implementation foundation evidence

| WBS | Foundation capability | Production artifacts | Test evidence | Verification |
|---|---|---|---|---|
| WBS-01.01 | Go workspace, API/worker/admin entrypoints, modular-monolith package skeleton, chi router, SQLite driver, pinned sqlc/goose tools | `go.mod`, `cmd/`, `internal/`, `db/sqlc.yaml` | `tests/backend/unit/scaffold_test.go`: `NFR-PLATFORM-001`, `NFR-PLATFORM-002` | `go test ./...`, `go vet ./...`, build all three commands, tool version checks, architecture gate |
| WBS-01.02 | React/TypeScript/Vite workspace, strict type/env configuration, `@` alias, routing/query providers, Tailwind/shadcn/Lucide dependencies | `web/package.json`, `web/package-lock.json`, `web/tsconfig*.json`, `web/vite.config.ts`, `web/src/` | `tests/frontend/unit/scaffold.test.mjs`: `NFR-FRONTEND-001` đến `NFR-FRONTEND-004` | `npm run test:scaffold`, `npm run typecheck`, `npm run build`, production dependency audit, architecture gate |
| WBS-01.03 | Semantic light/dark tokens, shadcn/ui primitives, Sonner-backed Toast contract, Lucide-only accessible icon wrapper | `web/components.json`, `web/src/index.css`, `web/src/components/ui/` | `tests/frontend/unit/design-system.test.mjs`: `NFR-DESIGN-001` đến `NFR-DESIGN-005` | frontend unit tests, strict typecheck, production build, dependency tree/audit, architecture gate |
| WBS-01.04 | Centralized test root, Go package paths, external Vitest/Playwright configs, reusable app/DB/render/fake harness skeletons | `tests/config/`, `tests/helpers/`, `web/package.json` | `tests/backend/unit/harness_test.go`, `tests/backend/integration/harness_test.go`, `tests/frontend/unit/runner.test.ts`, `tests/frontend/component/button.test.tsx`, `tests/e2e/runner.spec.ts`, `tests/frontend/unit/test-root.test.mjs`: `NFR-TEST-001` đến `NFR-TEST-007` | `go test ./tests/...`, `go vet ./tests/...`, Node scaffold tests, Vitest unit/component, Playwright E2E smoke, frontend typecheck/build, dependency audit, architecture gate |
| WBS-01.05 | Root command contract for generation, migration, lint/build, suite runners, development, Compose lifecycle and authoritative verification; security selects executable `TestSEC_*` cases and deferred performance is explicitly non-passing | `Makefile` | `tests/frontend/unit/makefile.test.mjs`: `NFR-COMMAND-001` đến `NFR-COMMAND-006`; WP-02 `SEC-*` cases selected by `make test-security` | `make generate`, `make migrate`, `make migrate-status`, `make lint`, `make build`, `make test-unit`, `make test-integration`, `make test-e2e`, `make test-security`, negative `make test-performance`, `make test-all`, `make verify`, architecture gate |
| WBS-01.06 | Go formatting/vet/Staticcheck, type-aware ESLint, strict TypeScript, frontend build, semantic OpenAPI lint, migration ordering and generated-code freshness | `Makefile`, `go.mod`, `redocly.yaml`, `web/eslint.config.js`, `web/package.json`, `scripts/check-migrations.sh`, `scripts/check-generated.sh` | `tests/frontend/unit/quality-gates.test.mjs`: `NFR-QUALITY-001` đến `NFR-QUALITY-004` | `make lint`, `make build`, `make test-unit`, `make test-integration`, `make verify`, production/full dependency audit, architecture gate |
| WBS-01.07 | Native and Compose local workflow, multi-stage production image, public development configuration, secret/data exclusions, explicit persistent volumes and migration-before-API lifecycle | `.env.example`, `.gitignore`, `.dockerignore`, `Dockerfile`, `docker-compose.yml`, `README.md`, `Makefile` | `tests/frontend/unit/local-environment.test.mjs`: `NFR-LOCAL-001` đến `NFR-LOCAL-009` | native migrate-before-dev sequence, Compose one-shot migration dependency/shared volume, public cookie placeholder consistency, `docker compose config`, clean Compose smoke, `make verify`, architecture gate |
| WBS-02.01 | Typed process configuration for app mode, HTTP, SQLite, cookies, storage, SMTP, AI, limits and observability with production safety validation; production rejects missing or repository-distributed cookie placeholders without leaking their values | `internal/platform/config/config.go`, `cmd/api/main.go`, `cmd/worker/main.go`, `cmd/admin/main.go`, `.env.example`, `docker-compose.yml` | `tests/backend/unit/config_test.go`: `NFR-CONFIG-001` đến `NFR-CONFIG-007`; `tests/backend/integration/config_process_test.go`: `SEC-CONFIG-001` | backend config tests, API/worker/admin invalid-production process tests, valid production config, Compose placeholder consistency, `make test-security`, `make lint`, `make build`, `make test-integration`, `make verify`, architecture gate |
| WBS-02.02 | SQLite runtime with verified WAL, foreign keys, busy timeout, single-connection writer pool, transaction runner, health check and graceful close | `internal/platform/database/runtime.go`, `tests/helpers/dbharness/harness.go` | `tests/backend/integration/database_runtime_test.go`: `NFR-DATABASE-001` đến `NFR-DATABASE-005` | architecture gate, Go vet/Staticcheck for affected packages, integration tests, `make verify` |
| WBS-02.03 | Embedded forward-only Goose migration runner, `schema_versions`, admin migrate/status commands, non-mutating exact-schema readiness and incompatible-migration backup/recovery runbook | `db/migrations/`, `internal/platform/database/migrator.go`, `internal/platform/database/schema_readiness.go`, `cmd/admin/main.go`, `docs/operations/database-migrations.md` | `tests/backend/integration/migration_test.go`: `NFR-MIGRATION-001` đến `NFR-MIGRATION-003`, `NFR-MIGRATION-005`, `NFR-MIGRATION-007`; `tests/frontend/unit/migration-packaging.test.mjs`: `NFR-MIGRATION-004`, `NFR-MIGRATION-006` | clean/current/failed migration readiness, forward upgrade preserves existing audit data, migration ordering, admin command smoke, architecture gate, build, race-enabled integration tests, `make verify` |
| WBS-02.04 | Injectable UUIDv4 ID generator, UTC clock, sqlc-compatible transaction boundary and canonical mutable-record metadata/concurrency conventions | `internal/platform/idgen/`, `internal/platform/clock/`, `internal/platform/database/transaction.go`, `internal/platform/persistence/`, `docs/architecture/persistence-conventions.md` | `tests/backend/unit/platform_primitives_test.go`: `NFR-PRIMITIVES-001`, `NFR-PRIMITIVES-002`, `NFR-CONCURRENCY-001`; `tests/backend/integration/database_runtime_test.go`: `NFR-CONCURRENCY-002` | architecture gate, Go vet/Staticcheck, build, race-enabled backend tests, `make verify` |
| WBS-02.05 | Root HTTP middleware for correlation, commit-safe buffered recovery, redacted structured logging, body/CORS/security/timeout controls and canonical application-error envelopes | `internal/platform/httpx/`, `internal/platform/apperror/`, `internal/platform/config/config.go`, `cmd/api/main.go`, `.env.example`, `docker-compose.yml` | `tests/backend/integration/http_middleware_test.go`: `NFR-HTTP-001` đến `NFR-HTTP-008`; `tests/backend/unit/config_test.go` | write-header/body-then-panic regression, architecture gate, Go vet/Staticcheck, repeated race-enabled middleware tests, build, `make verify` |
| WBS-02.06 | Validated immutable actor context for staff plus purpose/resource-scoped candidate, operation/resource-scoped system and action/job-scoped anonymous actors; deny-by-default tenant/resource/action policy helpers and protected-route actor resolution | `docs/decisions/0007-immutable-non-staff-authorization-scope.md`, `internal/platform/auth/`, `internal/platform/httpx/actor.go` | `tests/backend/unit/actor_policy_test.go`: `NFR-AUTHZ-001`, `NFR-AUTHZ-002`, `SEC-AUTHZ-001` đến `SEC-AUTHZ-004`, `SEC-TENANT-001`, `SEC-PUBLIC-001`; `tests/backend/integration/actor_middleware_test.go`: `NFR-AUTHZ-003`, `SEC-AUTHN-001`, `SEC-AUTHN-002` | candidate/system/public negative matrix, 404 tenant/resource vs 403 action distinction, race-enabled backend tests, architecture gate, Go vet/Staticcheck, build, `make verify` |
| WBS-02.07 | Tenant-scoped append-only audit schema, canonical identified/anonymous actor representation, insert-only sqlc repository and transaction-participating writer; opaque audit changes chỉ nhận allowlisted canonical transitions hoặc value-free field markers, reject arbitrary/nested/oversized metadata | `docs/decisions/0008-allowlisted-audit-changes.md`, `db/migrations/00002_audit_events.sql`, `db/migrations/00003_anonymous_audit_actor.sql`, `db/queries/audit.sql`, `internal/platform/database/sqlcgen/`, `internal/audit/` | `tests/backend/unit/audit_writer_test.go`: `FR13-UNIT-001`, `FR13-UNIT-002`, `SEC-AUDIT-003`; `tests/backend/integration/audit_writer_test.go`: `FR13-INT-001` đến `FR13-INT-003`, `SEC-AUDIT-001`, `SEC-AUDIT-002`; `tests/backend/integration/migration_test.go`: `NFR-MIGRATION-007` | raw email/token/CV/answer/AI context/search query/file binary bypass matrix, generic/naming/nested/size rejection, canonical transition persistence, anonymous identity constraint, preserved append-only/data upgrade, race/security suites, architecture gate, `make verify` |
| WBS-02.08 | OpenAPI-conformant liveness and DB-only readiness that requires the exact embedded schema, JSON operational logging, masked actor/tenant access context, process metrics registry and HTTP request/error/latency observations | `cmd/api/main.go`, `internal/platform/database/schema_readiness.go`, `internal/platform/logging/`, `internal/platform/observability/`, `internal/platform/httpx/`, `README.md` | `tests/backend/unit/observability_test.go`: `NFR-OBSERVABILITY-001` đến `NFR-OBSERVABILITY-003`; `tests/backend/integration/health_observability_test.go`: `NFR-HEALTH-001` đến `NFR-HEALTH-004`, `NFR-OBSERVABILITY-004`; `tests/backend/integration/actor_middleware_test.go`: `NFR-OBSERVABILITY-005` | fresh/current/ahead/broken schema readiness, local API health smoke, race-enabled backend tests, architecture gate, OpenAPI lint, build, `make verify` |
