# Task entrypoints (ops_and_deploy §0.2 / §6.5).
SHELL := /bin/bash
TAG ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
# Production stack = base + hardening override (compose.prod.yml).
COMPOSE := docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml
SERVICES := gateway account commerce payment entitlement nailforge forge-worker admin
DBS := account_db commerce_db payment_db entitlement_db forge_db forge_worker_db admin_db

.PHONY: up down release ci backup test e2e migrate-% build-% mcp-release

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) down

# Build every service image with the git-sha tag (release step 1).
release:
	for svc in $(SERVICES); do \
		docker build --build-arg SERVICE=$$svc -t windborne/$$svc:$(TAG) backend/ || exit 1; \
	done
	docker build -t windborne/web:$(TAG) web/
	@echo "built tag $(TAG); set IMAGE_TAG=$(TAG) in .env then: make up"

build-%:
	docker build --build-arg SERVICE=$* -t windborne/$*:$(TAG) backend/

# Cross-compile windborne-mcp for all platforms and publish to MinIO so the
# gateway serves them at /v1/mcp/releases/* (mcp_access_spec §9). Requires
# the stack (MinIO) running; release.sh runs this as best-effort step 7.
mcp-release:
	scripts/build_mcp_release.sh $(TAG) dist/mcp
	scripts/publish_mcp_release.sh dist/mcp

# Manual rollback helper only -- migrate down never runs automatically
# (ops_and_deploy §2.1). Usage: make migrate-payment DIRECTION=down N=1
DIRECTION ?= up
N ?=
migrate-%:
	cd backend && go run ./cmd/migrate --service $* --direction $(DIRECTION) $(if $(N),--steps $(N),)

backup:
	scripts/backup_pg.sh
	scripts/backup_minio.sh

# CI pipeline (ops_and_deploy §6.5). Worker is Go in v0.2 (scope sync),
# so the Python lane is folded into the Go lane.
ci:
	cd backend && go vet ./... && go test ./...
	scripts/secret_scan.sh

test:
	cd backend && go test ./...

# Full-stack acceptance smoke (ops_and_deploy §6.2): builds images, raises
# deploy/compose.test.yml with provider mocks, drives SCOPE §9 key rows.
e2e:
	scripts/e2e_smoke.sh
