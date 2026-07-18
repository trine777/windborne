# Windborne Ops Agent

Centralized agent-facing operations folder for server selection, deployment,
recovery, backup, and observability.

The directory does not replace existing production assets:

- Compose definitions: `../deploy/`
- Executable operations: `../scripts/`
- Canonical runbooks: `../docs/ops/runbooks/`
- Architecture and capacity evidence: `../docs/ops/`

## Quick Start

```bash
cd ops-agent
./bin/ops doctor
./bin/ops targets
./bin/ops context
./bin/ops doctor-gcp
./bin/ops gcp-describe
./bin/ops gcp-release-readiness
./bin/ops release-source <full-main-sha>
./bin/ops env-check
./bin/ops staging-env-check
```

Common operations:

```bash
./bin/ops status
./bin/ops logs gateway
./bin/ops staging <git-tag>
./bin/ops release <git-tag>
./bin/ops rollback [git-tag]
./bin/ops backup-pg
./bin/ops backup-minio
./bin/ops restore-pg <db> <dump.gz> --yes
```

The environment checks are read-only and redact by construction: failures
name the missing or malformed key but never print its value. Both release
lanes require real DeepSeek and official WeChat APIv3 credentials; mock/test
price overrides are rejected. Mutating commands refuse to run outside a
versioned `/srv/windborne/releases/<sha>` directory unless an operator
explicitly enables a local sandbox with `OPS_ALLOW_LOCAL_MUTATION=1`.

`restore-pg`, server creation, resize, firewall changes, DNS cutover, and
secret changes require explicit human approval.

The registered Google Compute Engine candidate is:

```text
project:  trine-383507
zone:     asia-northeast1-b
instance: instance-20260716-093847
state:    ready_for_bootstrap
role:     greenfield Demo
```

Current verified state is maintained in
`inventory/gcp-instance-20260716-audit.yaml`; the latest application/CD probe
is `inventory/release-readiness-20260718.yaml`. The infrastructure lifecycle is
`ready_for_bootstrap`: storage, Docker, IAP access, snapshots, static IP, host
tooling, and service restart checks are complete.

Owner decision on 2026-07-18: Vultr is deprecated and its historical
PostgreSQL, MinIO, users, orders, and runtime materials will not be restored.
The GCP host is a greenfield Demo target; Vultr is not a deployment or rollback
target.

The 2026-07-18 probe found no release directory, shared environment files, or
application containers on the host. Demo cutover remains blocked until the
shared environments pass `env-check` and `staging-env-check`, an immutable
release source is selected, application staging passes, Cloudflare 80/443 origin access is configured,
off-host backups for newly created Demo data are ready, and Discord plus
external dead-man alert delivery is verified.

`doctor-gcp` and `gcp-describe` remain read-only. They stop with exit `2` when
the Google Cloud CLI is missing or unauthenticated.

## Directory

```text
ops-agent/
├── SKILL.md
├── AGENTS.md
├── README.md
├── manifest.yaml
├── bin/ops
├── inventory/targets.yaml
├── inventory/active-gcp.env
├── modules/
│   ├── server-selection.md
│   ├── google-cloud.md
│   ├── host-bootstrap.md
│   ├── deployment.md
│   ├── backup-recovery.md
│   └── observability.md
└── state/
```

The recommended Google Cloud starting point is documented in
`modules/server-selection.md`. Host acceptance and the remaining application
gates are documented in `modules/host-bootstrap.md`.
