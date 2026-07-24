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
make dev-web
```

The API, worker and admin commands are scaffold entrypoints. Their long-running
lifecycle and configuration loading begin in WP-02, so `make dev-api` currently
performs a successful startup smoke check and exits.

Useful commands:

```bash
make help
make migrate-status
make migrate
make dev-api
make dev-worker
make test-all
```

Migrations are embedded in the admin binary and run separately before
application startup. They are forward-only in production; see
`docs/operations/database-migrations.md` before an incompatible schema change.

## Docker Compose quick start

```bash
cp .env.example .env
make compose-up
make compose-ps
make compose-logs
make compose-down
```

The web development server is available at `http://localhost:5173`. The API
container is built and smoke-started, but it exits until the server lifecycle
is implemented by WP-02.

Compose stores SQLite and filesystem assets in the named
`recruitment-automation-app-data` volume. `make compose-down` preserves that
volume. To remove local data intentionally, use Docker's explicit volume
removal command after confirming the volume name; never use production data for
local development.

## Configuration and secrets

`.env.example` contains public local-development defaults, not credentials.
Keep `.env` untracked. External SMTP and AI providers are disabled by default;
their credentials and runtime adapters are introduced by their owning work
packages. Before using a non-development mode, replace both local-only cookie
keys and provide secrets through the deployment environment.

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
