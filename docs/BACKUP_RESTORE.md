# Backup & Restore

## Backup Procedure

```bash
pg_dump -h 127.0.0.1 -U listmonk -d listmonk -F c -f deftlyreach-$(date +%F).dump
```

Generate a SHA-256 manifest using `deftly.BuildBackupManifest` (or `sha256sum`) and store backups offsite with encrypted rest storage.

## Verification

Before deleting old backups, verify archive integrity against its manifest (`deftly.VerifyBackupManifest` or `sha256sum -c`).

## Restore Procedure

```bash
pg_restore -h 127.0.0.1 -U listmonk -d listmonk --clean --if-exists deftlyreach-YYYY-MM-DD.dump
```

Always test restores into a staging database first.
