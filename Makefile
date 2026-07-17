# Task entrypoints (ops_and_deploy §0.2 / §6.5).
SHELL := /bin/bash
TAG ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
# Production stack = base + hardening override (compose.prod.yml).
COMPOSE := docker compose --env-file .env -f deploy/docker-compose.yml -f deploy/compose.prod.yml
# Pre-release (staging) stack = base + staging override, isolated from prod by
# the -p windborne-staging project name (own volumes/networks/containers) and
# the staging port map (8080/8443, grafana 3002). Runs on the SAME host as prod
# (ops_and_deploy §8) — "用完即 down" to respect the 4C8G memory budget.
STAGING := docker compose -p windborne-staging --env-file .env.staging -f deploy/docker-compose.yml -f deploy/compose.staging.yml
# Long-lived local integration stack. It is standalone, loopback-only, and
# reads .env.localtest rather than production/staging credentials.
LOCALTEST := docker compose -p windborne-localtest --env-file .env.localtest -f deploy/compose.localtest.yml
SERVICES := gateway account commerce payment entitlement nailforge forge-worker admin
DBS := account_db commerce_db payment_db entitlement_db forge_db forge_worker_db admin_db

.PHONY: up down release ci backup test e2e migrate-% build-% mcp-release \
        staging-up staging-down staging-nuke staging-config staging-ps staging-logs staging-goldline \
        localtest-init localtest-config localtest-build localtest-up localtest-down localtest-nuke \
        localtest-ps localtest-logs localtest-health localtest-smoke \
        coolify-bootstrap versions

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) down

# 版本可见性:各环境当前跑的镜像 tag + 回滚目标(release.sh 写的上一版)。
versions:
	@echo "正式(prod)  IMAGE_TAG = $$(grep -E '^IMAGE_TAG=' .env 2>/dev/null | head -1 | cut -d= -f2 | cut -d' ' -f1 || echo '-')"
	@echo "上一版(回滚) prev    = $$(cat .env.image_tag.prev 2>/dev/null || echo '-')"
	@echo "预发布(stg) IMAGE_TAG = $$(grep -E '^IMAGE_TAG=' .env.staging 2>/dev/null | head -1 | cut -d= -f2 | cut -d' ' -f1 || echo '-(未配)')"
	@echo "本机 git HEAD        = $$(git rev-parse --short HEAD 2>/dev/null || echo '-')"
	@echo "正式实跑镜像:"; $(COMPOSE) ps --format '  {{.Service}}\t{{.Image}}' 2>/dev/null | grep -E 'windborne/' || echo "  (栈未运行)"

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

# ---- pre-release (staging) stack (ops_and_deploy §8) -----------------------
# Isolated from prod by -p windborne-staging; reads .env.staging (gitignored).
# These wrap the exact command release.sh runs for its staging goldline gate.
staging-config:                 ## validate merged staging compose (CI gate)
	@[ -f .env.staging ] || { echo "missing .env.staging (cp .env.staging.example .env.staging)"; exit 2; }
	$(STAGING) config --quiet && echo "staging compose OK"

staging-up: staging-config      ## raise the isolated staging stack
	$(STAGING) up -d
	@echo "staging edge -> http://localhost:8080  (grafana 127.0.0.1:3002)"

staging-ps:                     ## staging stack status
	$(STAGING) ps

staging-logs:                   ## tail one staging service: make staging-logs SVC=account
	$(STAGING) logs -f --tail 100 $(SVC)

staging-goldline:               ## GL-1..5 real-edge smoke against the live staging stack
	set -a; . ./.env.staging; set +a; scripts/staging_goldline.sh

staging-down:                   ## stop staging, KEEP volumes (fast re-up; "用完即 down")
	$(STAGING) down

staging-nuke:                   ## stop staging AND wipe its volumes (clean slate)
	$(STAGING) down -v

# ---- long-lived local integration stack (docs/ops/runbooks/local_test.md) --
# Data survives localtest-down/up. Only localtest-nuke removes its volumes.
localtest-init:                 ## create .env.localtest and generate local-only secrets
	scripts/localtest_init.sh

localtest-config: localtest-init ## validate the standalone local-test compose
	$(LOCALTEST) config --quiet
	@echo "local-test compose OK"

localtest-build: localtest-config ## build all application images from this checkout
	$(LOCALTEST) build

localtest-up: localtest-config   ## build/update and raise the persistent local stack
	$(LOCALTEST) up -d --build --remove-orphans
	@echo "web       -> http://127.0.0.1:$$(grep '^LOCALTEST_EDGE_PORT=' .env.localtest | cut -d= -f2)"
	@echo "gateway   -> http://127.0.0.1:$$(grep '^LOCALTEST_GATEWAY_PORT=' .env.localtest | cut -d= -f2)"
	@echo "minio     -> http://127.0.0.1:$$(grep '^LOCALTEST_MINIO_CONSOLE_PORT=' .env.localtest | cut -d= -f2)"

localtest-ps: localtest-init     ## show local-test containers
	$(LOCALTEST) ps

localtest-logs: localtest-init   ## tail all or one service: make localtest-logs SVC=forge-worker
	$(LOCALTEST) logs -f --tail 100 $(SVC)

localtest-health: localtest-init ## check core browser/API/provider surfaces
	@set -euo pipefail; set -a; . ./.env.localtest; set +a; \
	curl -fsS "http://127.0.0.1:$${LOCALTEST_EDGE_PORT:-18080}/" >/dev/null; \
	curl -fsS "http://127.0.0.1:$${LOCALTEST_GATEWAY_PORT:-18088}/healthz" >/dev/null; \
	curl -fsS "http://127.0.0.1:$${LOCALTEST_ADMIN_PORT:-18091}/healthz" >/dev/null; \
	curl -fsS "http://127.0.0.1:$${LOCALTEST_VMQ_PORT:-18089}/healthz" >/dev/null; \
	curl -fsS "http://127.0.0.1:$${LOCALTEST_BTCPAY_PORT:-18090}/healthz" >/dev/null; \
	curl -fsS "http://127.0.0.1:$${LOCALTEST_MINIO_PORT:-19000}/minio/health/live" >/dev/null; \
	echo "local-test health OK"

localtest-smoke: localtest-init  ## non-destructive register -> pay -> wallet -> forge goldline
	scripts/localtest_smoke.sh

localtest-down: localtest-init   ## stop containers and KEEP Postgres/NATS/MinIO data
	$(LOCALTEST) down

localtest-nuke: localtest-init   ## stop containers and DELETE all local-test data
	$(LOCALTEST) down -v --remove-orphans

# ---- Coolify visual deploy platform (deploy/coolify/README.md) -------------
# Installs the Coolify control plane on a LINUX host (the VPS or a separate
# small box) -- NOT macOS. After it's up, onboard via the Web UI per the README.
coolify-bootstrap:              ## install Coolify on a Linux host (run on the VPS)
	sudo bash scripts/coolify_bootstrap.sh
