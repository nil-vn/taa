# Recruitment Automation MVP

Modular-monolith scaffold for the recruitment automation platform. Product
scope and implementation order are defined by `spec.md` and
`implement-plan.md`.

## Prerequisites

- Go 1.26.5
- Node.js 22.12 or newer with npm
- Docker with Compose v2 for the container workflow

## Native quick start

```bash
cp .env.example .env
npm ci --prefix web
make verify
make dev
```

The API listens on `APP_HTTP_ADDR` and exposes liveness/readiness at
`/api/v1/health/live` and `/api/v1/health/ready`. The worker remains a scaffold
entrypoint until its WP-04 lifecycle is implemented. `make dev` runs the
separate admin migration command to completion before it starts the API and
frontend. If a migration fails, the development API is not started.

Useful commands:

```bash
make help
make migrate-status
make migrate
make dev-api
make dev-worker
make test-all
make test-security
```

Migrations are embedded in the admin binary and run separately before
application startup. They are forward-only in production; see
`docs/operations/database-migrations.md` before an incompatible schema change.
Starting `make dev-api` directly does not migrate; run `make migrate` first.
An API connected to a missing, behind, ahead or malformed migration history
stays live for diagnostics but returns `503` from readiness.

`make test-security` is a required executable gate. Performance coverage is
deferred to the work packages that introduce representative workloads:
`make test-performance` reports `NOT RUN` and exits non-zero until then, while
`make test-all` records that deferral without presenting it as passing
evidence.

## Docker Compose quick start

```bash
cp .env.example .env
make compose-up
make compose-ps
make compose-logs
make compose-down
```

The web development server is available at `http://localhost:5173`, and the API
is available at `http://localhost:8080`.

Compose stores SQLite and filesystem assets in the named
`recruitment-automation-app-data` volume. `make compose-down` preserves that
volume. A one-shot `migrate` service mounts that same volume; Compose starts the
API only after migration exits successfully. A migration failure therefore
leaves the API stopped. To remove local data intentionally, use Docker's
explicit volume removal command after confirming the volume name; never use
production data for local development.

## Configuration and secrets

`.env.example` contains public local-development defaults, not credentials.
Keep `.env` untracked. External SMTP and AI providers are disabled by default;
their credentials and runtime adapters are introduced by their owning work
packages. Before using a non-development mode, replace both local-only cookie
keys and provide secrets through the deployment environment. Production mode
fails fast when either documented development placeholder is retained or a
cookie key is missing; configuration errors identify only the field and never
echo the rejected key.

`APP_CORS_ALLOWED_ORIGINS` is a comma-separated exact-origin allowlist. Leave it
empty for same-origin deployments; configured production origins must use
HTTPS. Wildcards, paths, queries and credential-bearing URLs are rejected.

## Repository workflow

All tests live under `tests/`. Run the authoritative gate from the repository
root:

```bash
make verify
```

See `CONTRIBUTING.md` for WBS selection, traceability and pull-request evidence.
