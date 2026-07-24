# Repository Instructions

These instructions apply to every file in this repository and to every human or automated coding agent.

## 1. Sources of truth

Read the documents relevant to the task before changing code. Resolve conflicts in this order:

1. `spec.md` — product requirements and MVP scope.
2. Accepted ADRs in `docs/decisions/` — architecture decisions.
3. `docs/architecture/domain-glossary.md` — canonical terms, enums and states.
4. `docs/architecture/authorization-matrix.md` — authorization rules.
5. `api/openapi.yaml` and `docs/architecture/api-conventions.md` — API contract.
6. `implement-plan.md` — implementation order, dependencies and acceptance gates.
7. Source code.

Do not silently resolve a conflict in favor of code. Update the governing document or add an ADR first.

## 2. Required task workflow

For every task:

1. Identify the WBS ID and FR/NFR IDs.
2. Confirm dependencies and Definition of Ready in `implement-plan.md`.
3. Read the related glossary, authorization matrix and ADR sections.
4. Update OpenAPI before or with an API implementation.
5. Add migration/query changes before repository/service implementation.
6. Implement backend policy/domain behavior before wiring UI actions.
7. Add tests under `tests/` and update traceability.
8. Run `scripts/check-architecture.sh` and the relevant verification commands.
9. Mark a WBS checkbox complete only after its acceptance criteria pass.

If the requested behavior changes scope, security, domain semantics or architecture, stop implementation and update the spec/ADR/contracts first.

## 3. Architecture boundaries

- The backend is a modular monolith. Keep domain modules under `internal/<module>` and platform concerns under `internal/platform`.
- Domain/service layers contain business rules. HTTP transport only parses, validates, invokes services and maps responses.
- Transport code must not contain SQL or access database handles directly.
- A module must not reach into another module's repository. Use an application service, explicit interface or internal event.
- Production code must never import from `tests/`.
- Do not create generic `utils`, `common` or `helpers` packages. Put behavior in its owning domain/platform package.
- External SDK types must not escape adapter packages.
- API and worker may share application/domain code but must use separate entrypoints and lifecycle configuration.

## 4. Tenant and authorization rules

- Authorization is deny-by-default and enforced in the backend service/policy layer.
- Every tenant-owned table/resource/query includes and filters by `tenant_id`.
- Resolve tenant from the authenticated actor context; never trust `tenant_id` supplied by a client payload.
- Repository queries must scope tenant/resource before loading; do not load globally and authorize afterward.
- Enforce role, assignment, capability and resource state for every action.
- Candidate is not a membership role. Candidate access uses a hashed, expiring, purpose-bound magic token.
- Return `404 resource_not_found` for resources outside the actor's tenant/scope to avoid existence disclosure.
- Sensitive mutations and data exports require an audit event; record it in the same transaction where applicable.
- Never weaken backend authorization because the frontend hides an action.

## 5. Data and API rules

- Use canonical enum values from the domain glossary. Do not introduce aliases.
- Store timestamps in UTC and expose RFC 3339.
- Use UUID/ULID public IDs; never expose SQLite row IDs.
- Keep `Application.status` separate from `current_stage_key`.
- Mutable concurrent resources use integer `version`; stale updates return `409 version_conflict`.
- API fields use `snake_case`; errors use the standard `code`, `message`, `details`, `request_id` envelope.
- List endpoints must paginate and whitelist filters/sorts.
- Database changes require a versioned migration, updated queries and integration tests.
- SQLite production behavior must preserve WAL, foreign keys, busy timeout, short transactions and a single writer deployment.
- Jobs and external side effects must be idempotent; never place raw secret, token, file binary or unnecessary PII in job payloads.

## 6. External providers and sensitive data

- AI, mail, storage and malware scanning are accessed only through their approved adapter interfaces.
- Do not call real external providers from automated tests.
- Storage keys must be opaque and must not contain names, email addresses or other PII.
- Files remain quarantined until validated/scanned; only `clean` files are downloadable.
- Do not log passwords, cookies, CSRF values, bearer/magic tokens, raw search queries, CV content, assessment answers or AI context.
- AI output is a suggestion requiring human review. It must never automatically move, reject or hire an application.

## 7. Frontend and UI rules

- Use React, TypeScript, Tailwind CSS, shadcn/ui and Lucide Icons.
- Do not add another icon library without an accepted ADR.
- Use semantic design tokens/CSS variables; avoid hard-coded feature colors.
- Every UI change considers light, dark and system themes plus tenant branding.
- Every page/component implements appropriate loading, empty, error, forbidden and conflict states.
- Keyboard access, focus management, accessible names and WCAG 2.1 AA contrast are required for core flows.
- UI permission checks improve UX only; they do not replace backend authorization.

## 8. Test rules

- All test cases live under the single repository root `tests/`.
- Do not place `*_test.go` in `cmd/`, `internal/` or other production directories.
- Do not place `*.test.ts(x)` or `*.spec.ts(x)` in `web/src`.
- Shared fixtures, factories, fakes and harnesses live under `tests/fixtures` or `tests/helpers`.
- Backend tests use public/package contracts. Do not export production internals only for tests.
- Test IDs must reference the relevant requirement: `FRxx-UNIT-nnn`, `FRxx-INT-nnn`, `FRxx-E2E-nnn`, `SEC-AREA-nnn` or `PERF-AREA-nnn`.
- Every resource endpoint needs positive, validation, unauthenticated, unauthorized/assignment and cross-tenant coverage.
- Inject clock, ID generator and providers so tests do not depend on wall time, network or execution order.
- Test fixtures must not contain real PII or secrets.

## 9. Verification and change control

- Run `scripts/check-architecture.sh` for every change.
- Once WP-01 provides it, `make verify` is the authoritative local and CI gate.
- API changes require OpenAPI and traceability updates in the same change.
- Requirement changes require updates to spec, affected architecture documents, WBS and tests.
- Architecture changes require a new ADR. Do not rewrite an Accepted ADR to hide history; supersede it.
- Do not mark a task or milestone complete merely because code compiles. Its documented tests and acceptance criteria must pass.
