# Implementation Compliance Checklist

Use this checklist during design, implementation, review and milestone acceptance. “N/A” requires a written reason.

## 1. Task readiness

- [ ] WBS ID and related FR/NFR IDs are identified.
- [ ] All dependencies in `implement-plan.md` are complete.
- [ ] Relevant spec, glossary, authorization matrix, API conventions and ADRs were reviewed.
- [ ] Scope is inside MVP; out-of-scope behavior has not been added implicitly.
- [ ] Acceptance criteria and required test suites are known before coding.

## 2. Domain and architecture

- [ ] Canonical domain terms/enums are used without aliases.
- [ ] Business rules live in domain/service, not HTTP handler or UI component.
- [ ] Module boundaries are respected; no direct cross-module repository access.
- [ ] Platform concern is placed under `internal/platform`; domain behavior remains in its owner module.
- [ ] External SDK is isolated behind an approved adapter.
- [ ] No generic `utils/common/helpers` production package was introduced.
- [ ] Any architecture change has a new Proposed/Accepted ADR.

## 3. Tenant and authorization

- [ ] Resource ownership and `tenant_id` are explicit in schema/query/service.
- [ ] Tenant comes from actor context, not request payload.
- [ ] Repository query filters tenant before returning the resource.
- [ ] Role, assignment and capability checks match the authorization matrix.
- [ ] Candidate uses a purpose-bound magic token, not membership role/session.
- [ ] Out-of-scope resource returns `404`; in-scope forbidden action returns `403`.
- [ ] Sensitive mutation/export writes a redacted audit event.
- [ ] Deactivated membership/session and revoked token lose access immediately as specified.

## 4. API contract

- [ ] OpenAPI was updated before or with implementation.
- [ ] JSON uses `snake_case`; timestamp and enum values follow conventions.
- [ ] Request validation and standard error envelope are defined.
- [ ] List endpoint paginates and whitelists filters/sorts.
- [ ] Mutable concurrent resource uses `version` and returns `409 version_conflict`.
- [ ] Staff mutation declares session + CSRF; candidate/public endpoint declares its security explicitly.
- [ ] PII response uses appropriate cache controls and public projection does not leak internal fields.
- [ ] Breaking contract change has an explicit migration/version plan.

## 5. Database and jobs

- [ ] Versioned migration, sqlc/query changes and indexes/constraints are included.
- [ ] Foreign keys and uniqueness cannot link/collide across tenants.
- [ ] SQLite transaction is short and compatible with single-writer constraints.
- [ ] Soft-delete and archived domain status are not confused.
- [ ] Background work is enqueued transactionally where needed.
- [ ] Job/provider side effects are idempotent and retry-safe.
- [ ] Job payload excludes raw tokens, binary, secrets and unnecessary PII.
- [ ] Migration from previous schema and clean database are both tested.

## 6. Security and privacy

- [ ] Authentication, CSRF, rate limit and input/body/upload limits are applied where relevant.
- [ ] Logs do not include password, cookie, token, raw search, CV, answers or AI context.
- [ ] File upload validates size, MIME/checksum and scanning state; downloads re-authorize.
- [ ] User-controlled/AI HTML or rich text is sanitized at the correct boundary.
- [ ] Export prevents spreadsheet formula injection.
- [ ] AI context is tenant-isolated/redacted and never triggers automatic hiring decisions.
- [ ] Secret/configuration is loaded from approved environment/secret mechanism.

## 7. Frontend and UX

- [ ] Uses shadcn/ui, Lucide and semantic design tokens.
- [ ] No new icon library or hard-coded feature colors.
- [ ] Light, dark, system and tenant branding behavior were verified.
- [ ] Loading, empty, error, forbidden, not-found and conflict states are implemented as applicable.
- [ ] Keyboard, focus, screen-reader name and WCAG contrast were considered.
- [ ] Responsive behavior was verified at desktop, tablet and mobile widths.
- [ ] Frontend permission state mirrors backend but does not replace it.

## 8. Tests and traceability

- [ ] All tests/fixtures/fakes are under `tests/`; none are beside production code.
- [ ] Test names/metadata include FR/NFR IDs.
- [ ] Positive and validation failure cases exist.
- [ ] Unauthenticated, unauthorized/assignment and cross-tenant cases exist for resource APIs.
- [ ] Version conflict/concurrent mutation is tested where applicable.
- [ ] External services use fakes; tests do not require network or real credentials.
- [ ] Tests are isolated from order, wall clock and shared database state.
- [ ] Traceability matrix points to actual test path/ID.

## 9. Operations and observability

- [ ] Logs include request/job correlation without sensitive data.
- [ ] Metrics cover new external call, background job or critical workflow.
- [ ] Failure/retry/dead-letter behavior is operable and documented.
- [ ] Health/readiness behavior remains correct.
- [ ] Backup/restore or migration runbook is updated when persistence/storage changes.
- [ ] New production configuration is documented in `.env.example` and deployment docs.

## 10. Merge gate

- [ ] `./scripts/check-architecture.sh` passes.
- [ ] `make verify` passes once available.
- [ ] Relevant unit, integration, component, E2E, security and performance suites pass.
- [ ] OpenAPI validates and generated artifacts are current.
- [ ] No unresolved critical/high security finding.
- [ ] WBS checkbox remains open until all acceptance criteria above are satisfied.

## 11. Milestone gate

- [ ] Every WBS task in the milestone has completion evidence.
- [ ] Traceability contains no untested in-scope FR/NFR.
- [ ] Milestone E2E journey passes on a clean staging-like environment.
- [ ] Cross-tenant attack suite passes.
- [ ] Known limitations and deferred scope are documented, not hidden in code TODOs.
- [ ] Acceptance report is stored under `docs/verification/`.
