SHELL := /usr/bin/env bash
.SHELLFLAGS := -euo pipefail -c
.DEFAULT_GOAL := help
.NOTPARALLEL: verify test-all

GO_BUILD_CACHE ?= /tmp/recruitment-automation-go-build-cache
STATICCHECK_CACHE ?= /tmp/recruitment-automation-staticcheck-cache
GO_COMMAND := env -u GOROOT GOCACHE="$(GO_BUILD_CACHE)" go
GO_FLAGS ?= -buildvcs=false
SECURITY_TEST_PATTERN ?= ^TestSEC_
MIGRATION_DB ?=
MIGRATION_DIR := db/migrations
COMPOSE_FILE ?= docker-compose.yml
ENV_FILE ?= .env
LOAD_ENV = if [[ -f "$(ENV_FILE)" ]]; then set -a; source "$(ENV_FILE)"; set +a; fi;
MIGRATION_DB_OVERRIDE = $(if $(strip $(MIGRATION_DB)),APP_DB_PATH="$(MIGRATION_DB)",)

.PHONY: help generate migrate migrate-status lint build \
	test-unit test-integration test-e2e test-security test-performance test-all \
	architecture verify dev dev-api dev-worker dev-web \
	compose-up compose-down compose-logs compose-ps

help: ## Show available repository commands.
	@awk 'BEGIN {FS = ":.*## "; print "Usage: make <target>\n"} /^[a-zA-Z0-9_-]+:.*## / {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

generate: ## Run Go generation and sqlc when SQL inputs exist.
	@$(GO_COMMAND) generate ./...
	@if find db/migrations -maxdepth 1 -type f -name '*.sql' -print -quit | grep -q . \
		&& find db/queries -maxdepth 1 -type f -name '*.sql' -print -quit | grep -q .; then \
		$(GO_COMMAND) tool sqlc generate -f db/sqlc.yaml; \
	else \
		echo "sqlc generate skipped: no SQL schema/query inputs yet"; \
	fi

migrate: ## Apply all pending SQLite migrations (override MIGRATION_DB as needed).
	@$(LOAD_ENV) $(MIGRATION_DB_OVERRIDE) $(GO_COMMAND) run $(GO_FLAGS) ./cmd/admin migrate

migrate-status: ## Show SQLite migration status (override MIGRATION_DB as needed).
	@$(LOAD_ENV) $(MIGRATION_DB_OVERRIDE) $(GO_COMMAND) run $(GO_FLAGS) ./cmd/admin migrate status

lint: ## Run formatting checks, Go vet and strict frontend typecheck.
	@unformatted="$$(find cmd internal tests -type f -name '*.go' -print0 | xargs -0 -r gofmt -l)"; \
	if [[ -n "$$unformatted" ]]; then \
		echo "Go files require gofmt:" >&2; \
		echo "$$unformatted" >&2; \
		exit 1; \
	fi
	@$(GO_COMMAND) vet $(GO_FLAGS) ./...
	@XDG_CACHE_HOME="$(STATICCHECK_CACHE)" $(GO_COMMAND) tool staticcheck ./...
	@npm --prefix web run lint
	@npm --prefix web run typecheck
	@npm --prefix web run lint:openapi
	@./scripts/check-migrations.sh
	@./scripts/check-generated.sh

build: ## Build all Go entrypoints and the frontend production bundle.
	@$(GO_COMMAND) build $(GO_FLAGS) ./cmd/...
	@npm --prefix web run build

test-unit: ## Run backend unit and frontend unit/component suites.
	@$(GO_COMMAND) test $(GO_FLAGS) ./tests/backend/unit/...
	@npm --prefix web run test:scaffold
	@npm --prefix web run test:unit

test-integration: ## Run backend integration and migration harness suites.
	@$(GO_COMMAND) test $(GO_FLAGS) ./tests/backend/integration/...

test-e2e: ## Run the Playwright suite; use Compose automatically once its file exists.
	@if [[ -f "$(COMPOSE_FILE)" ]] && docker info >/dev/null 2>&1; then \
		$(MAKE) --no-print-directory compose-up; \
		trap '$(MAKE) --no-print-directory compose-down' EXIT; \
		npm --prefix web run test:e2e; \
	elif [[ -f "$(COMPOSE_FILE)" ]]; then \
		echo "Compose stack skipped: Docker daemon is not available"; \
		npm --prefix web run test:e2e; \
	else \
		echo "Compose stack skipped: $(COMPOSE_FILE) is not available yet"; \
		npm --prefix web run test:e2e; \
	fi

test-security: ## Run every executable Go security case and fail if none are selected.
	@packages=(./tests/backend/unit/... ./tests/backend/integration/...); \
	if find tests/security -type f -name '*_test.go' -print -quit | grep -q .; then \
		packages+=(./tests/security/...); \
	fi; \
	$(GO_COMMAND) test $(GO_FLAGS) "$${packages[@]}" \
		-run '$(SECURITY_TEST_PATTERN)' \
		-json | awk '\
			{ print } \
			/"Action":"pass".*"Test":"TestSEC_/ { passed = 1 } \
			END { \
				if (!passed) { \
					print "security tests failed: no passing TestSEC_* case was executed" > "/dev/stderr"; \
					exit 1; \
				} \
			}'

test-performance: ## Run performance tests, or fail explicitly while the suite is deferred.
	@if find tests/performance -type f -name '*_test.go' -print -quit | grep -q .; then \
		$(GO_COMMAND) test $(GO_FLAGS) ./tests/performance/...; \
	else \
		echo "performance tests NOT RUN: no representative workload exists yet; deferred to its owning work package" >&2; \
		exit 2; \
	fi

test-all: test-unit test-integration test-e2e test-security ## Run every currently required suite in dependency order.
	@if find tests/performance -type f -name '*_test.go' -print -quit | grep -q .; then \
		$(MAKE) --no-print-directory test-performance; \
	else \
		echo "performance suite NOT RUN (deferred): invoke 'make test-performance' to confirm its non-pass status"; \
	fi

architecture: ## Run the architecture governance gate.
	@./scripts/check-architecture.sh

verify: architecture lint build test-all ## Run the authoritative local verification gate.

dev: migrate ## Migrate the configured database, then start API and frontend development processes.
	@$(MAKE) --no-print-directory -j2 dev-api dev-web

dev-api: ## Run the API entrypoint.
	@$(LOAD_ENV) $(GO_COMMAND) run $(GO_FLAGS) ./cmd/api

dev-worker: ## Run the worker entrypoint.
	@$(LOAD_ENV) $(GO_COMMAND) run $(GO_FLAGS) ./cmd/worker

dev-web: ## Run the Vite development server.
	@$(LOAD_ENV) npm --prefix web run dev

compose-up: ## Build, migrate, then start the local Compose stack.
	@test -f "$(COMPOSE_FILE)" || { echo "Missing $(COMPOSE_FILE); it is introduced by WBS-01.07" >&2; exit 2; }
	@docker compose -f "$(COMPOSE_FILE)" up -d --build

compose-down: ## Stop and remove the local Compose stack.
	@test -f "$(COMPOSE_FILE)" || { echo "Missing $(COMPOSE_FILE); it is introduced by WBS-01.07" >&2; exit 2; }
	@docker compose -f "$(COMPOSE_FILE)" down

compose-logs: ## Follow logs from the local Compose stack.
	@test -f "$(COMPOSE_FILE)" || { echo "Missing $(COMPOSE_FILE); it is introduced by WBS-01.07" >&2; exit 2; }
	@docker compose -f "$(COMPOSE_FILE)" logs -f

compose-ps: ## Show local Compose service status.
	@test -f "$(COMPOSE_FILE)" || { echo "Missing $(COMPOSE_FILE); it is introduced by WBS-01.07" >&2; exit 2; }
	@docker compose -f "$(COMPOSE_FILE)" ps
