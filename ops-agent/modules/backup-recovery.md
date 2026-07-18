# Backup And Recovery Module

## Canonical Assets

| Operation | Entry point | Authorization |
|---|---|---|
| PostgreSQL backup | `./bin/ops backup-pg` | auto |
| MinIO backup | `./bin/ops backup-minio` | auto |
| PostgreSQL restore | `./bin/ops restore-pg <db> <dump.gz> --yes` | confirm_required |
| Restore runbook | `../../docs/ops/runbooks/restore_pg.md` | confirm_required |

## Current Limits

- PostgreSQL and MinIO backups currently land under repository `backups/`.
- The GCP host has a 50 GiB filesystem at `/srv/windborne-backups`.
- Backups on the same host do not protect against host or disk loss.
- PostgreSQL has a restore script with a pre-restore snapshot.
- MinIO has no canonical restore script yet.

## Google Cloud Requirement

Before cutover:

- copy PostgreSQL dumps and MinIO archives to a private Cloud Storage bucket;
- enable object versioning or retention according to the chosen policy;
- use a dedicated service account with write-only backup permissions where
  practical;
- configure scheduled persistent-disk snapshots;
- alert on backup age, upload failure, and snapshot failure;
- perform one restore drill from Cloud Storage, not from the source VM.

Disk snapshots complement application backups; they do not replace database
and object-level recovery tests.

## Recovery Acceptance

- dump/archive integrity check passes;
- restore target and authorization are explicit;
- pre-restore evidence is retained;
- dependent services are verified afterward;
- account ledger, payment state, object downloads, and alert delivery pass;
- measured RTO/RPO is recorded.
