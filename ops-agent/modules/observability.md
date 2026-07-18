# Observability Module

## Canonical Assets

| Concern | Source |
|---|---|
| Prometheus | `../../deploy/observability/prometheus/` |
| Alertmanager | `../../deploy/observability/alertmanager/` |
| Agent context | `../../scripts/ops_context.sh` |
| Alert dispatch | `../../docs/ops/runbooks/alert_dispatch.md` |
| Long-term assessment | `../../docs/ops/unattended_operations_2026-07-16/article.md` |

## Current Critical Gap

When `DISCORD_WEBHOOK_URL` is empty, Alertmanager renders a noop receiver.
The public Discord invite is not an alerting webhook. Alert delivery must be
tested separately.

Prometheus and Alertmanager currently share the production host failure domain.
Host loss can therefore remove both the service and its alert sender.

## Required External Signals

- homepage synthetic probe;
- dynamic API probe;
- storage/presigned download probe;
- host dead-man heartbeat;
- SSH/IAP control-channel probe;
- container/service `up` signal;
- disk, memory, and connection pressure;
- PostgreSQL and MinIO backup freshness;
- Discord webhook delivery and resolved notification.

## Agent Rules

- Do not declare healthy from homepage status alone.
- Correlate external probes with source-host context.
- Restart a failed component at most once before escalation.
- Include timestamps, target ID, endpoint, status, latency, and last known tag
  in Discord incident messages.
- Keep external monitoring outside the production VM and Google project
  failure path when possible.
