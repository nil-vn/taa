## Summary

<!-- State the user-visible/technical outcome, not only the files changed. -->

## Traceability

- WBS ID(s):
- FR/NFR ID(s):
- Related issue:
- Relevant ADR(s):

## Change type

- [ ] Contract/API
- [ ] Database/migration
- [ ] Backend/domain
- [ ] Frontend/UI
- [ ] Background job/provider
- [ ] Security/privacy
- [ ] Documentation/governance only

## Architecture and authorization

- Tenant scope and ownership:
- Allowed actor/role/assignment:
- Denied/out-of-scope behavior:
- Audit events added or changed:
- Module boundaries/adapters affected:

## Contract and data

- [ ] OpenAPI updated, or N/A with reason below.
- [ ] Migration/query/index updated, or N/A with reason below.
- [ ] Optimistic `version` behavior handled, or N/A.
- [ ] Error envelope, pagination and validation follow API conventions.

N/A reasons:

## UI/UX

- [ ] shadcn/ui and Lucide rules followed, or N/A.
- [ ] Light, dark, system and tenant branding verified, or N/A.
- [ ] Loading, empty, error, forbidden and conflict states handled, or N/A.
- [ ] Keyboard/accessibility and responsive behavior verified, or N/A.

Screenshots/recordings for applicable UI:

## Tests

<!-- All paths must be under tests/. Include requirement IDs and exact commands. -->

- Test paths/IDs:
- Commands run:
- Results:

- [ ] Positive path covered.
- [ ] Validation/error path covered.
- [ ] Authentication/authorization covered, or N/A.
- [ ] Cross-tenant access covered, or N/A.
- [ ] External providers are faked; no real network/credentials used.
- [ ] Traceability matrix updated to actual tests.

## Security and operations

- [ ] No secret, token, PII, CV, answer or AI context added to logs/jobs.
- [ ] Failure, retry and idempotency behavior handled, or N/A.
- [ ] Metrics/runbook/configuration updated, or N/A.
- [ ] No unresolved critical/high security finding.

## Verification gate

- [ ] `./scripts/check-architecture.sh`
- [ ] `make verify`, or N/A until WP-01 establishes it.
- [ ] Relevant unit/integration/component/E2E/security/performance suites pass.
- [ ] `docs/architecture/compliance-checklist.md` reviewed.
- [ ] WBS task will only be marked complete after acceptance criteria pass.
