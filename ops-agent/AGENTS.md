# Windborne Ops Agent Context

This directory is the operations control plane. Existing files under
`deploy/`, `scripts/`, and `docs/ops/runbooks/` remain authoritative execution
sources.

## Context Probe

Before any action:

1. Confirm the repository root with `./bin/ops root`.
2. Run `./bin/ops doctor`.
3. Read `inventory/targets.yaml`.
4. For a Google target, run `./bin/ops doctor-gcp` and
   `./bin/ops gcp-describe` before host access.
5. Run `./bin/ops context` only on a host that contains the Windborne repo.
6. Check `git status --short`; never overwrite unrelated local changes.
7. For mutations, open the referenced runbook under `docs/ops/runbooks/`.

Minimum evidence:

- selected target and lifecycle state;
- current/previous image tag;
- container state and health;
- firing alerts or Alertmanager reachability;
- PostgreSQL and MinIO backup timestamps;
- disk usage;
- control-channel availability;
- Discord webhook delivery status.

## Situation Routing

| Situation | Machine-checkable criterion | Route |
|---|---|---|
| No target selected | No exact ID from `inventory/targets.yaml` | Stop and request a target ID |
| Target blocked | `lifecycle: blocked` | Read-only diagnosis only |
| Google Cloud planning | Target ID starts with `gcp-` and lifecycle is `planned` | Read `modules/server-selection.md`; do not provision without approval |
| Google instance provisioned but unverified | `lifecycle: provisioned_unverified` | Run `doctor-gcp`, `gcp-describe`, and `gcp-ip`; remain read-only |
| Google instance verified but not hardened | `lifecycle: verified_needs_hardening` | Read the audit blockers; infrastructure mutation requires approval |
| Google host ready for bootstrap | `lifecycle: ready_for_bootstrap` | Read `modules/host-bootstrap.md`; select an immutable release source and pass both environment contracts before building |
| Google CLI unavailable | `doctor-gcp` exits `2` with missing `gcloud` | Install/authenticate CLI with human approval; do not infer instance details |
| Google instance verified | Describe output confirms machine, disk, network, service account, scheduling, and status | Update inventory before bootstrap |
| Local prerequisites missing | `./bin/ops doctor` exits nonzero | Fix tooling or escalate; no deployment |
| Stack state needed | Any diagnosis or mutation request | Run `./bin/ops context` first |
| Release environment readiness | Shared env files exist | Run `./bin/ops env-check` and `./bin/ops staging-env-check`; report key names only |
| Release source selection | Owner supplies a full main SHA | Run `./bin/ops release-source <sha>` before host sync |
| Candidate validation | Release requested but production must remain untouched | `./bin/ops staging <tag>` |
| Normal release | Staging gate passed and production is reachable | Read `release.md`, then `./bin/ops release <tag>` |
| New release regression | Current tag correlates with health failure and previous tag exists | Read `rollback.md`, then `./bin/ops rollback [tag]` |
| Single container unhealthy | Exactly one service unhealthy; host and dependencies reachable | Inspect logs, restart once if runbook permits, then verify |
| Host/control channel unavailable | SSH/IAP fails or context cannot be collected | Use provider console; collect evidence; escalate before mutation |
| Backup stale | PG older than 26h or MinIO older than 8d | Run the relevant backup once; if it fails, escalate with logs |
| Data corruption suspected | Invariant failure, damaged DB, or restore request | Read `restore_pg.md`; `confirm_required`; preserve pre-restore evidence |
| Alert delivery silent | Alertmanager receiver is noop or webhook test fails | Restore Discord webhook and external dead-man monitoring |
| Capacity pressure | Memory >85%, swap persistent, CPU >70% for 15m, or disk >80% | Read server selection module; scale vertically before redesign |

## Authorization

| Class | Examples | Agent authority |
|---|---|---|
| Read-only | context, status, logs, config validation | auto |
| Reversible | staging validation, release through all gates, rollback to known tag | auto with after-action report |
| Controlled recovery | single-service restart, manual backup retry | auto only when routing criteria match |
| Destructive | PostgreSQL restore, migration down, volume deletion | confirm_required |
| Infrastructure mutation | VM creation, resize, DNS cutover, firewall, snapshots, secret changes | confirm_required |

Never expose `.env`, private keys, webhook URLs, provider tokens, or database
credentials in output.

## Acceptance Self-Check

After a mutation:

- command exit code is `0`;
- final output contains `OPS_RESULT OK` when the canonical script supports it;
- `./bin/ops context` reports the expected stack and tag;
- dynamic API and object-storage paths are verified, not only the homepage;
- alert delivery can transition from firing to resolved;
- rollback/cancel path remains available;
- the report records unresolved unknowns.

## Failure Handling And Escalation

- Retry at most once and only for a transient, identified failure.
- Never loop restart, failover, DNS changes, or restore attempts.
- Escalate immediately for split-brain risk, database corruption, missing
  backups, unknown production tag, unavailable cloud console, or repeated
  authentication failure.
- Attach target ID, timestamps, context JSON, relevant `OPS_STEP` lines, and
  the shortest useful log excerpt.

## State Protocol

Runtime traces may be written under `state/` using:

`state/<UTC timestamp>_<target>_<operation>.json`

Each trace should contain:

- request and authorization class;
- before/after context;
- commands invoked without secret values;
- exit codes;
- verification result;
- escalation or rollback decision.

`state/` is intentionally ignored by Git. Durable operational knowledge belongs
in the canonical runbook, not in transient traces.
