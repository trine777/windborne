---
name: windborne-ops
description: Operate, deploy, recover, and monitor Windborne from a single agent-facing control directory.
version: 0.2.0
---

# Windborne Operations Skill

## Intent

Use this folder as the single entry point for Windborne infrastructure and
production operations. The agent reads current state first, selects a route
from `AGENTS.md`, and invokes the existing repository scripts through
`bin/ops`.

This skill manages:

- server selection and target inventory;
- production and staging deployment;
- release and rollback;
- PostgreSQL and MinIO backup/recovery;
- monitoring, alerting, and incident evidence;
- controlled migration to Google Cloud.

## Legend

| Term | Meaning |
|---|---|
| target | A deployable environment listed in `inventory/targets.yaml` |
| context | A read-only JSON snapshot from `bin/ops context` |
| canonical script | Existing executable under repository `scripts/` |
| runbook | Agent-consumable procedure under `docs/ops/runbooks/` |
| auto | Agent may execute and report afterward |
| confirm_required | A human must explicitly approve each execution |
| blocked | Preconditions are not met; no mutation is allowed |

## Inputs And Outputs

Inputs:

- requested operation;
- target ID;
- repository and Docker state;
- `inventory/targets.yaml`;
- current context JSON;
- relevant runbook.

Outputs:

- command result and exit code;
- `OPS_STEP` / `OPS_RESULT` evidence where supported;
- before/after context for mutations;
- escalation report when acceptance checks fail.

Secrets never belong in this folder. Read them from the target's secret store
or the repository `.env` according to existing production policy.

## Execution

1. Read `AGENTS.md`.
2. Run `./bin/ops doctor`.
3. Read `inventory/targets.yaml` and select exactly one target.
4. Collect state with `./bin/ops context`.
5. Route by current evidence, not by a fixed sequence.
6. Read the canonical runbook before any mutation.
7. Before a release, prove the full SHA with `./bin/ops release-source`, then
   run `./bin/ops env-check` and `./bin/ops staging-env-check`. Never print
   credential values; a failed contract is a hard stop.
8. Execute through `./bin/ops`; do not duplicate deployment logic.
8. Re-run context and verify the operation-specific acceptance criteria.

## Acceptance

An operation is accepted only when:

- one target was explicitly selected;
- the target is not marked `blocked`;
- all preconditions passed;
- authorization matches the requested operation;
- the command exited successfully;
- post-operation health checks passed;
- an evidence summary identifies verified, inferred, and unknown facts.

## Failure

- Exit `2` or a failed precondition means stop without retrying blindly.
- A single reversible retry is allowed only when the runbook explicitly
  permits it.
- Restore, migration down, secret changes, DNS cutover, and destructive volume
  operations always require explicit human confirmation.
- If control access is unavailable, use the cloud provider console or IAP
  recovery route; do not change DNS to mask an unknown origin failure.
- Write new operational knowledge back to the canonical runbook after the
  incident is resolved.
