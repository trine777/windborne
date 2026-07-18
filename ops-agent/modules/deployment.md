# Deployment Module

## Canonical Assets

| Concern | Source |
|---|---|
| Base stack | `../../deploy/docker-compose.yml` |
| Production limits | `../../deploy/compose.prod.yml` |
| Staging override | `../../deploy/compose.staging.yml` |
| Release | `../../scripts/release.sh` |
| Environment contract | `../../scripts/release_env_check.sh` |
| Rollback | `../../scripts/rollback.sh` |
| Production launch | `../../docs/ops/runbooks/production_launch.md` |
| Release runbook | `../../docs/ops/runbooks/release.md` |
| Rollback runbook | `../../docs/ops/runbooks/rollback.md` |

## Agent Entry Points

```bash
./bin/ops staging <tag>
./bin/ops release <tag>
./bin/ops release-source <full-main-sha>
./bin/ops env-check [--first-deploy]
./bin/ops staging-env-check
./bin/ops rollback [tag]
./bin/ops status
./bin/ops logs <service>
```

## Deployment Gates

Release is allowed only after:

- repository state is understood;
- target is reachable and not blocked;
- production and staging secret files are mode `0600` and pass their
  read-only environment contracts;
- DeepSeek and official WeChat APIv3 are configured with real credentials in
  both release lanes; no payment test-price override is present;
- CI/build succeeds;
- staging goldline succeeds;
- previous image tag is retained;
- production health verification succeeds.

`--skip-staging`, `--skip-ci`, `--allow-dirty`, and `--first-deploy` change the
risk profile. The agent must mention them explicitly in its report.

`--first-deploy` also proves the approved nail-pack archive exists, matches the
pinned SHA-256, and is a non-empty gzip tar before Docker build or rollout.

## Google Compute Engine Bootstrap Boundary

VM provisioning, IAM, IAP, firewall, static IP, snapshot policies, and DNS
cutover are infrastructure mutations and require explicit approval.

The registered candidate `gcp-instance-20260716` is
`ready_for_bootstrap`. Storage separation, IAP-only SSH, static IP, Docker,
snapshots, and host tooling are complete. Application release remains blocked
until an immutable remote commit/tag is selected and staging, Cloudflare,
off-host backup for newly created Demo data, and alert-delivery gates pass.

## Active Migration Decision (2026-07-18)

The owner deprecated `vultr-production` and selected the registered Google
Compute Engine instance as a **greenfield Demo environment**. Historical Vultr
PostgreSQL, MinIO, users, orders, and runtime materials are intentionally
discarded. Do not spend release time restoring the old host, copying its data,
or preserving it as a rollback source.

This decision removes the legacy-data restore gate. It does not remove the
need to back up and restore-test data created after the GCP Demo starts.

After the VM exists, the existing `production_launch.md` remains the canonical
host bootstrap procedure. The first Google-specific acceptance checks are:

- port 22 is not publicly exposed;
- IAP SSH works;
- only 80/443 are publicly reachable;
- the static IP is registered as the Cloudflare origin;
- DeepSeek and Hugging Face egress tests pass;
- snapshot policy and off-host application backups for new Demo data are active.

Do not use the local worktree as a release source. The 2026-07-18 release
readiness audit observed `8ab67b8564507ccf8e63cb6832407264c5c8f66c` on
`origin/main`; it is only a candidate until the owner selects it explicitly.
Use `release-source` to prove any selected 40-character SHA is immutable and
already merged into `origin/main`.
