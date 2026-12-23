# Deployment Guide (DeftlyReach)

A hardened Docker Compose template is provided at [docker-compose.deftlyreach.yml](file:///Users/shivamkumar/.gemini/antigravity/scratch/DeftlyReach/docker-compose.deftlyreach.yml).

## Prerequisites

- Docker & Docker Compose v2
- TLS-terminating reverse proxy (e.g., Caddy or Nginx)
- SMTP relay credentials

## Quick Start

```bash
cp config.toml.sample config.toml
# Set strong LISTMONK_db__password and LISTMONK_app__admin_password in .env
docker compose -f docker-compose.deftlyreach.yml up -d
```

## Hardening Checklist

- Bind application port to `127.0.0.1:9000` behind HTTPS reverse proxy.
- Use non-root container user and `no-new-privileges:true`.
- Keep PostgreSQL on an internal Docker network (not exposed publicly).
- Verify health checks and configure automated `pg_dump` backups with SHA-256 manifests.

> **Verification status:** `docker-compose.deftlyreach.yml` is provided as a hardened configuration template. Full container startup was not executed in this environment because no Docker daemon was running during verification.
