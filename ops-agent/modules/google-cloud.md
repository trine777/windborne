# Google Cloud Module

## Active Candidate

```text
project:  trine-383507
region:   asia-northeast1
zone:     asia-northeast1-b
instance: instance-20260716-093847
```

The non-secret runtime profile is stored in
`../inventory/active-gcp.env`.

## Verified State

The instance has passed Compute API and IAP SSH inspection.

| Item | Actual state |
|---|---|
| Lifecycle | `ready_for_bootstrap` |
| Status | `RUNNING` |
| Machine | `n2-standard-4`, 4 vCPU / 16 GiB |
| OS | Debian 13 trixie, x86_64 |
| Storage | 30 GiB boot + 100 GiB Docker + 50 GiB local backup |
| Public IP | `34.153.208.71`, reserved as `windborne-origin-ip` |
| Docker | Engine 29.6.1 / Compose 5.3.1, active and enabled |
| Google Ops Agent | active |
| Snapshot | all disks daily, 14-day retention, guest flush disabled |
| SSH | IAP works; public tcp/22 and tcp/3389 are denied |
| Deletion protection | enabled; all disks `autoDelete=false` |
| Toolchain | Go 1.25.12, Make 4.4.1, ripgrep 14.1.1 |
| Host safety | 4 GiB swap, unattended upgrades enabled |

Detailed evidence:
`../inventory/gcp-instance-20260716-audit.yaml`.

The machine is ready for application bootstrap. Production cutover is still
blocked by release-source selection, off-host backup identity, restore and
staging validation, Cloudflare origin rules, and external alert delivery.

## Read-Only Commands

```bash
./bin/ops doctor-gcp
./bin/ops gcp-describe
./bin/ops gcp-status
./bin/ops gcp-ip
./bin/ops gcp-console
./bin/ops gcp-release-readiness
```

Host access after IAM/IAP verification:

```bash
./bin/ops gcp-ssh
./bin/ops gcp-ssh --command 'uname -a'
```

`gcp-ssh` opens a remote shell or runs the supplied command. It does not deploy
Windborne by itself.

## Verification Checklist

The API, host, storage, firewall, and service-restart fields are recorded.
Before production cutover:

1. Select an immutable remote commit or tag; do not copy the dirty local tree.
2. Create a dedicated VM/backup service account with minimum required
   permissions, including Cloud Storage backup writes.
3. Perform staging, backup upload, PostgreSQL restore, and MinIO recovery
   checks.
4. Configure Cloudflare 80/443 origin access and DNS.
5. Configure and test Discord webhook plus an external dead-man monitor.
6. Perform the deferred controlled reboot in an approved maintenance window.

## Lifecycle

```text
provisioned_unverified
  -> verified_needs_hardening
  -> ready_for_bootstrap (current)
  -> bootstrap_in_progress
  -> staging_validated
  -> ready_for_cutover
  -> production
```

Any failed infrastructure check returns the target to
`provisioned_unverified` or `blocked`.

## Mutation Boundary

The following require explicit approval:

- installing or authenticating the Google Cloud CLI;
- changing machine type or disk;
- reserving/changing IP addresses;
- firewall or IAM changes;
- adding snapshot policies;
- starting host bootstrap;
- Cloudflare DNS cutover;
- deleting or stopping the instance.
