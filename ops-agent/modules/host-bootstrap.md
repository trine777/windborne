# Host Bootstrap SOP

## Target

This SOP applies to `gcp-instance-20260716`. Infrastructure bootstrap is
complete, but application deployment and public cutover are not.

## Completed Baseline

- Debian 13 trixie on `n2-standard-4` (4 vCPU / 16 GiB).
- 30 GiB boot disk, 100 GiB Docker disk, and 50 GiB local-backup disk.
- All disks use `pd-balanced`, daily snapshots, 14-day retention, and
  `autoDelete=false`.
- Instance deletion protection, static IP, IAP-only SSH, and firewall logging.
- Docker Engine 29.6.1, Compose 5.3.1, Go 1.25.12, Make, ripgrep, jq, and rsync.
- 4 GiB swap with swappiness 10.
- Docker, containerd, Google Ops Agent, and unattended upgrades enabled.
- GitHub, Docker Registry, DeepSeek, Hugging Face, and Google Storage egress.
- Docker and Google Ops Agent restart recovery verified with zero workloads.

Detailed evidence is in
`../inventory/gcp-instance-20260716-audit.yaml`.

## Application Bootstrap

1. Select a full immutable commit SHA already merged into `origin/main` and
   prove it with `./bin/ops release-source <sha>`.
2. Let the PR-gated GitHub workflow sync it into
   `/srv/windborne/releases/<sha>` as the non-root deploy user.
3. Create `/srv/windborne/shared/.env` and `.env.staging` outside Git; restrict
   both to mode `0600`. Never put credential values in `ops-agent`.
4. From the synced release run `./ops-agent/bin/ops env-check
   [--first-deploy]` and `./ops-agent/bin/ops staging-env-check`. These gates
   require real DeepSeek and official WeChat credentials and never print their
   values.
5. Run `make ci` before building images.
6. Run the staging goldline with production resource limits.
7. Point `/srv/windborne/current` only after release verification succeeds.
8. Verify PostgreSQL and MinIO application backups, off-host upload, and a
   restore drill.
9. Verify dynamic API, object download, a real small-value WeChat payment,
   refund/notification state, and alert delivery.
10. Only then create Cloudflare origin rules and perform DNS cutover.

## Hard Stops

- Never deploy the current local dirty worktree.
- Never substitute mock LLM/payment credentials or a test price in a release
  environment.
- Do not treat the 50 GiB local-backup disk as disaster recovery.
- Do not expose Docker, PostgreSQL, MinIO, Prometheus, or Alertmanager ports.
- Do not open public SSH/RDP; use IAP.
- Do not cut over while the Discord receiver is noop or the dead-man monitor
  shares the VM failure domain.

## Recovery Checks

Before production, perform a controlled reboot during a maintenance window and
confirm:

- all three filesystems and swap return;
- Docker, containerd, and Google Ops Agent become active;
- IAP SSH remains available;
- application health and external probes recover;
- a firing test alert and its resolved notification reach Discord.

The reboot is intentionally deferred until a maintenance window is explicitly
approved.
