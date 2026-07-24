# Contributing

## 1. Before starting

1. Select one ready task from `implement-plan.md` and record its WBS ID.
2. Identify related FR/NFR rows in `docs/architecture/requirements-traceability.md`.
3. Read `AGENTS.md`, the domain glossary, authorization matrix, API conventions and relevant ADRs.
4. Confirm all dependency tasks are complete.
5. If the task changes product scope or an Accepted decision, update the governing document before code.

Do not combine unrelated WBS tasks in one change.

## 2. Implementation sequence

Use this sequence for a normal vertical slice:

```text
Requirement and authorization rule
→ OpenAPI contract
→ migration and SQL queries
→ domain/service/policy
→ transport/adapter
→ frontend
→ tests under tests/
→ traceability and documentation
→ verification
```

Pure infrastructure tasks may omit irrelevant steps, but must still document their acceptance evidence.

## 3. Branch and change scope

- Use a short branch name containing the WBS ID, for example `wbs-03-07-workspace-settings`.
- Keep commits reviewable and cohesive. Prefer contract/migration, backend, frontend and test commits when a slice is large.
- Do not mix cleanup or broad refactoring into a feature unless required by its acceptance criteria.
- Preserve unrelated user changes in a dirty worktree.

## 4. Contract and database changes

- Change `api/openapi.yaml` before or together with API code.
- Treat removal/rename, new required fields, enum semantic changes and security changes as breaking.
- Every database change requires a versioned migration and integration test using a migrated SQLite database.
- Use tenant-aware keys/constraints and verify cross-tenant IDs cannot form relationships.
- Mutable resources subject to concurrent edits must expose and enforce `version`.

## 5. Test placement

All tests must be placed under:

```text
tests/backend/unit/
tests/backend/integration/
tests/frontend/unit/
tests/frontend/component/
tests/e2e/
tests/security/
tests/performance/
tests/fixtures/
tests/helpers/
tests/config/
```

No test case, fixture, fake or test-only helper may be added beside production logic. Production code must not import test helpers.

## 6. Required verification

During WP-00, run:

```bash
./scripts/check-architecture.sh
```

After WP-01 establishes toolchains, run:

```bash
make lint
make build
make test-unit
make test-integration
make verify
```

Run E2E, security or performance suites whenever the change affects those areas. CI must invoke the same Make targets used locally.

## 7. Pull request requirements

- Complete `.github/pull_request_template.md` without deleting non-applicable checks; mark them N/A with a reason.
- Link WBS and FR/NFR IDs.
- Describe authorization, tenant scope, API, migration, audit and test impacts.
- Attach screenshots for UI in both light and dark mode when applicable.
- Include exact verification commands and outcomes.
- Update the traceability matrix from planned test patterns to real paths/IDs.

A PR is not ready when it has failing gates, missing contract changes, tests outside `tests/`, unresolved critical/high security findings or undocumented architecture changes.

## 8. Completing a WBS task

Only mark a task `[x]` when:

- Its implementation and documented acceptance criteria are complete.
- Required tests pass and are traceable to FR/NFR IDs.
- Architecture/API/database documentation is current.
- `scripts/check-architecture.sh` and `make verify` pass where available.
- Review feedback is resolved and no deferred work is hidden.

Record completion date and artifact paths for governance/architecture tasks.
