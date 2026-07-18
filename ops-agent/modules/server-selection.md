# Server Selection

## Decision

For the current Windborne architecture, use **Google Compute Engine**, not a
full-stack migration to Cloud Run or GKE.

## Registered Candidate

The following instance has been created and verified through the Compute
Engine API and IAP SSH:

- project: `trine-383507`;
- region: `asia-northeast1` (Tokyo);
- zone: `asia-northeast1-b`;
- instance: `instance-20260716-093847`;
- inventory target: `gcp-instance-20260716`;
- lifecycle: `ready_for_bootstrap`;
- actual machine: `n2-standard-4`, 4 vCPU / 16 GiB;
- actual OS: Debian 13;
- actual storage: 30 GiB boot, 100 GiB Docker, and 50 GiB local backup;
- actual public IP: `34.153.208.71`, reserved as `windborne-origin-ip`;
- access: IAP SSH with public SSH/RDP denied.

This corresponds to the budget/startup capacity profile, not the original
8-vCPU recommendation. Keep the existing 2 GiB PostgreSQL cap initially and
measure host builds plus staging overlap before raising limits.

Recommended production candidate:

- target: `gcp-primary`;
- region: `asia-southeast1` (Singapore);
- machine: `n2-custom-8-16384`, 8 vCPU / 16 GiB;
- disk: 200 GiB balanced persistent disk;
- OS: Ubuntu 24.04 LTS x86_64;
- network: reserved external IP for Cloudflare origin traffic;
- administration: SSH through IAP, no public port 22;
- backups: application-consistent PostgreSQL/MinIO export plus scheduled disk
  snapshots stored outside the source failure path.

Budget candidate:

- target: `gcp-budget`;
- machine: `e2-standard-4`, 4 vCPU / 16 GiB;
- disk: 150 GiB balanced persistent disk;
- use only after testing release-time build and staging contention.

## Why

The current stack is a single Docker Compose project with stateful PostgreSQL,
NATS JetStream, MinIO, Prometheus, and a local embedding model. Compute Engine
preserves this operating model and lets the existing release, rollback,
backup, and context scripts continue to work.

Cloud Run is not a drop-in host for the whole stack: its container filesystem
is in-memory and non-persistent when an instance stops, and instances have a
managed lifecycle. Stateless Go and web services can move there later, but the
stateful services must first move to managed products.

GKE adds a second orchestration system before the current workload needs it.
Use it only after horizontal scaling or multi-zone application replicas become
an actual requirement.

## Region

Default to Singapore because the current production host is already in
Singapore and Google Cloud offers E2/N2 capacity across three
`asia-southeast1` zones.

The registered candidate is in Tokyo. DeepSeek and Hugging Face egress checks
passed; client and Cloudflare origin latency still need measurement after
staging. Singapore (`asia-southeast1`) and Hong Kong (`asia-east2`) remain
comparison targets. Do not choose on geography alone.

## Upgrade Path

1. Single Compute Engine VM running the existing Compose stack.
2. Move backups to Cloud Storage and use scheduled disk snapshots.
3. Move PostgreSQL to Cloud SQL regional HA with PITR.
4. Move MinIO objects to Cloud Storage or another S3-compatible managed store.
5. Add a second application VM only after state is externalized.

Cloud SQL regional HA uses a primary and standby in separate zones with
synchronous disk replication and automatic failover. This is the preferred
Google-native path when single-host database downtime becomes unacceptable.

## References

- Google Compute Engine machine families:
  https://docs.cloud.google.com/compute/docs/machine-resource
- Google Cloud regions and zones:
  https://docs.cloud.google.com/compute/docs/regions-zones
- Cloud Run container lifecycle and filesystem:
  https://docs.cloud.google.com/run/docs/container-contract
- Cloud SQL PostgreSQL high availability:
  https://docs.cloud.google.com/sql/docs/postgres/high-availability
- IAP SSH/TCP forwarding:
  https://docs.cloud.google.com/iap/docs/using-tcp-forwarding
- Scheduled disk snapshots:
  https://docs.cloud.google.com/compute/docs/disks/scheduled-snapshots
