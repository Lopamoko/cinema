SHELL := /bin/bash
.DEFAULT_GOAL := help

COMPOSE := docker compose

# Public Go proxy is used as a fallback for environments where a corporate
# Go proxy is set globally but unreachable. Override GOPROXY in the shell to
# opt out.
GO_ENV := GOPROXY=$${GOPROXY:-https://proxy.golang.org,direct}

# backend/.env.local holds local-only secrets (TVA creds etc.) that must
# never be committed. For `make dev-*` targets we source it explicitly so
# per-service `cd apps/X && go run` invocations still pick values up.
# Absolute path because the targets cd into apps/ first.
ROOT := $(CURDIR)
DEV_ENV := $(shell test -f $(ROOT)/.env.local && echo "set -a; . $(ROOT)/.env.local; set +a;")

# DSN used by migrate targets. Aligns with .env defaults (58432 host port).
MIGRATE_DSN ?= postgres://cinema:cinema_dev@localhost:58432/cinema?sslmode=disable

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: env
env: ## Create .env from .env.example if missing
	@test -f .env || (cp .env.example .env && echo "Created .env from .env.example")

# ---------------------------------------------------------------------------
# Infra
# ---------------------------------------------------------------------------

.PHONY: up
up: env ## Start all infra services
	$(COMPOSE) up -d

.PHONY: up-core
up-core: env ## Start only Postgres + Redis (enough for ingest-api dev)
	$(COMPOSE) up -d postgres redis

.PHONY: down
down: ## Stop infra (keep volumes)
	$(COMPOSE) down

.PHONY: nuke
nuke: ## Stop infra and DELETE all volumes (destructive)
	$(COMPOSE) down -v

.PHONY: logs
logs: ## Tail infra logs
	$(COMPOSE) logs -f --tail=100

.PHONY: ps
ps: ## List running infra
	$(COMPOSE) ps

# ---------------------------------------------------------------------------
# Migrations
# ---------------------------------------------------------------------------

.PHONY: migrate-up
migrate-up: ## Apply all pending migrations
	cd apps/dbctl && $(GO_ENV) DBCTL_DSN="$(MIGRATE_DSN)" DBCTL_DIR="$(CURDIR)/db/migrations" go run . up

.PHONY: migrate-down
migrate-down: ## Roll back the last migration
	cd apps/dbctl && $(GO_ENV) DBCTL_DSN="$(MIGRATE_DSN)" DBCTL_DIR="$(CURDIR)/db/migrations" go run . down

.PHONY: migrate-status
migrate-status: ## Show migration state
	cd apps/dbctl && $(GO_ENV) DBCTL_DSN="$(MIGRATE_DSN)" DBCTL_DIR="$(CURDIR)/db/migrations" go run . status

.PHONY: migrate-create
migrate-create: ## Create a new timestamped migration (usage: make migrate-create NAME=add_thing)
	@test -n "$(NAME)" || (echo "NAME=<slug> required" && exit 1)
	cd apps/dbctl && $(GO_ENV) DBCTL_DIR="$(CURDIR)/db/migrations" go run . create $(NAME) sql

# ---------------------------------------------------------------------------
# ingest-api dev
# ---------------------------------------------------------------------------

.PHONY: dev-ingest
dev-ingest: ## Run ingest-api locally against the dev infra
	cd apps/ingest-api && $(GO_ENV) go run ./cmd/server

.PHONY: dev-ingest-temporal
dev-ingest-temporal: ## Run ingest-api with Temporal enabled (requires `make up`)
	cd apps/ingest-api && $(GO_ENV) TEMPORAL_ENABLED=true INGEST_API_LOG_FORMAT=console go run ./cmd/server

.PHONY: dev-worker
dev-worker: ## Run ingest-worker locally (requires `make up` and ffmpeg/ffprobe on PATH)
	cd apps/ingest-worker && $(DEV_ENV) $(GO_ENV) INGEST_WORKER_LOG_FORMAT=console go run ./cmd/worker

.PHONY: dev-worker-tva
dev-worker-tva: ## Run ingest-worker with DELIVERY_BACKEND=tva (requires TVA creds in .env.local)
	cd apps/ingest-worker && $(DEV_ENV) $(GO_ENV) DELIVERY_BACKEND=tva INGEST_WORKER_LOG_FORMAT=console go run ./cmd/worker

.PHONY: dev-ingest-tva
dev-ingest-tva: ## Run ingest-api with DELIVERY_BACKEND=tva + Temporal enabled
	cd apps/ingest-api && $(DEV_ENV) $(GO_ENV) DELIVERY_BACKEND=tva TEMPORAL_ENABLED=true INGEST_API_LOG_FORMAT=console go run ./cmd/server

.PHONY: build-ingest
build-ingest: ## Build ingest-api binary to bin/
	cd apps/ingest-api && $(GO_ENV) go build -o ../../bin/ingest-api ./cmd/server

.PHONY: build-worker
build-worker: ## Build ingest-worker binary to bin/
	cd apps/ingest-worker && $(GO_ENV) go build -o ../../bin/ingest-worker ./cmd/worker

.PHONY: build-moderate
build-moderate: ## Build the dev moderation CLI to bin/
	cd apps/ingest-worker && $(GO_ENV) go build -o ../../bin/moderate ./cmd/moderate

.PHONY: moderate-approve
moderate-approve: ## Approve a submission (usage: make moderate-approve SUBMISSION=<uuid>)
	@test -n "$(SUBMISSION)" || (echo "SUBMISSION=<uuid> required" && exit 1)
	cd apps/ingest-worker && $(GO_ENV) go run ./cmd/moderate approve $(SUBMISSION) $(REASON)

.PHONY: moderate-reject
moderate-reject: ## Reject a submission (usage: make moderate-reject SUBMISSION=<uuid> REASON='why')
	@test -n "$(SUBMISSION)" || (echo "SUBMISSION=<uuid> required" && exit 1)
	@test -n "$(REASON)" || (echo "REASON='...' required" && exit 1)
	cd apps/ingest-worker && $(GO_ENV) go run ./cmd/moderate reject $(SUBMISSION) "$(REASON)"

.PHONY: build-reconcile
build-reconcile: ## Build the ad-hoc reconcile CLI to bin/
	cd apps/ingest-worker && $(GO_ENV) go build -o ../../bin/reconcile ./cmd/reconcile

.PHONY: reconcile
reconcile: ## Trigger an immediate reconcile sweep and print the report
	cd apps/ingest-worker && $(GO_ENV) go run ./cmd/reconcile $(RECONCILE_ARGS)

.PHONY: reconcile-dry
reconcile-dry: ## Trigger a dry-run reconcile (count intended actions, no side effects)
	cd apps/ingest-worker && $(GO_ENV) go run ./cmd/reconcile --dry-run

# ---------------------------------------------------------------------------
# moderation-api (NestJS)
# ---------------------------------------------------------------------------

.PHONY: moderation-install
moderation-install: ## Install moderation-api npm deps
	cd apps/moderation-api && npm install

.PHONY: moderation-build
moderation-build: ## Build moderation-api
	cd apps/moderation-api && npm run build

.PHONY: dev-moderation
dev-moderation: ## Run moderation-api locally (watch mode)
	cd apps/moderation-api && npm run start:dev

.PHONY: moderation-test
moderation-test: ## Run moderation-api unit tests
	cd apps/moderation-api && npm test

.PHONY: moderation-test-e2e
moderation-test-e2e: ## Run moderation-api e2e tests (requires Postgres + Temporal)
	cd apps/moderation-api && npm run test:e2e

.PHONY: keycloak-import-realm
keycloak-import-realm: ## Import the cinema realm into the running Keycloak
	docker compose exec keycloak /opt/keycloak/bin/kc.sh import \
	  --dir /opt/keycloak/data/import \
	  --override true

# ---------------------------------------------------------------------------
# content-gateway (Go)
# ---------------------------------------------------------------------------

.PHONY: dev-gateway
dev-gateway: ## Run content-gateway locally against dev infra
	cd apps/content-gateway && $(GO_ENV) CONTENT_GATEWAY_LOG_FORMAT=console go run ./cmd/server

.PHONY: build-gateway
build-gateway: ## Build content-gateway binary to bin/
	cd apps/content-gateway && $(GO_ENV) go build -o ../../bin/content-gateway ./cmd/server

.PHONY: gateway-test
gateway-test: ## Run content-gateway unit tests
	cd apps/content-gateway && $(GO_ENV) go test ./... -count=1

# ---------------------------------------------------------------------------
# catalog-api (Go)
# ---------------------------------------------------------------------------

.PHONY: dev-catalog
dev-catalog: ## Run catalog-api locally (needs Postgres + Meilisearch + Temporal up)
	cd apps/catalog-api && $(GO_ENV) CATALOG_API_LOG_FORMAT=console go run ./cmd/server

.PHONY: build-catalog
build-catalog: ## Build catalog-api binary to bin/
	cd apps/catalog-api && $(GO_ENV) go build -o ../../bin/catalog-api ./cmd/server

.PHONY: catalog-test
catalog-test: ## Run catalog-api tests (integration tests skip if infra missing)
	cd apps/catalog-api && $(GO_ENV) go test ./... -count=1

.PHONY: catalog-sync
catalog-sync: ## Trigger an ad-hoc AniList sync (usage: make catalog-sync PAGES=10)
	cd apps/catalog-api && $(GO_ENV) go run ./cmd/sync --max-pages=$(or $(PAGES),10)

.PHONY: test
test: ## Run all Go tests (integration tests skip when infra is not reachable)
	cd apps/dbctl && $(GO_ENV) go test ./... -count=1
	cd apps/ingest-api && $(GO_ENV) go test ./... -count=1
	cd apps/ingest-worker && $(GO_ENV) go test ./... -count=1
	cd apps/content-gateway && $(GO_ENV) go test ./... -count=1
	cd apps/catalog-api && $(GO_ENV) go test ./... -count=1

.PHONY: test-e2e
test-e2e: up migrate-up ## Bring full infra up, migrate, run the complete test suite
	cd apps/ingest-api && $(GO_ENV) go test ./... -count=1
	cd apps/ingest-worker && $(GO_ENV) go test ./... -count=1
	cd apps/content-gateway && $(GO_ENV) go test ./... -count=1

.PHONY: vet
vet: ## Run go vet on all modules
	cd apps/ingest-api && $(GO_ENV) go vet ./...
	cd apps/ingest-worker && $(GO_ENV) go vet ./...
	cd apps/content-gateway && $(GO_ENV) go vet ./...
	cd apps/dbctl && $(GO_ENV) go vet ./...

.PHONY: fmt
fmt: ## Format Go code
	gofmt -w apps
