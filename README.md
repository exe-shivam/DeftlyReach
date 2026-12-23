# DeftlyReach — by Deftly Solutions

> **Own your audience. Control your delivery.**
>
> DeftlyReach is an AGPL-3.0 derivative of [listmonk](https://github.com/knadh/listmonk) (commit `1c53af73702547ed11ece6f0fa71cc7aab85772d`, originally authored by Kailash Nadh / `knadh`). All upstream copyright notices and the GNU AGPL-3.0 license are preserved intact. DeftlyReach is maintained by **Shivam Jaiswal / Deftly Solutions** and is **not** endorsed by or an official product of Kailash Nadh or Zerodha.
>
> See [docs/UPSTREAM_AUDIT.md](docs/UPSTREAM_AUDIT.md), [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), [docs/AGPL_COMPLIANCE.md](docs/AGPL_COMPLIANCE.md), [docs/ATTRIBUTION.md](docs/ATTRIBUTION.md), and [docs/CONTRIBUTION_TRACKER.md](docs/CONTRIBUTION_TRACKER.md).

### DeftlyReach Additions (`internal/deftly/`)
- **Deliverability & SMTP diagnostics:** metrics summary, SMTP error classifier, provider health tracker, bounce classification & per-domain store, SPF/DKIM/DMARC validator, queue health & backoff helper.
- **Consent & governance:** consent evidence validation, suppression enforcement, signed unsubscribe tokens, preferences, campaign approval state machine, automation loop/duplicate guard, IANA timezone schedule normalization.
- **Template safety & diagnostics:** email HTML XSS/accessibility checks and static responsive layout scorer.
- **Agency & security:** RBAC, cross-org isolation, security headers middleware, token-bucket rate limiter, webhook replay guard, SSRF outbound URL validator, secret-redacting audit log, SHA-256 backup manifest.
- **Hardened Compose template:** `docker-compose.deftlyreach.yml`.

---

## Upstream listmonk README

<a href="https://zerodha.tech"><img src="https://zerodha.tech/static/images/github-badge.svg" align="right" /></a>

[![listmonk-logo](https://user-images.githubusercontent.com/547147/231084896-835dba66-2dfe-497c-ba0f-787564c0819e.png)](https://listmonk.app)

listmonk is a standalone, self-hosted, newsletter and mailing list manager. It is fast, feature-rich, and packed into a single binary. It uses a PostgreSQL database as its data store.

[![listmonk-dashboard](https://github.com/user-attachments/assets/689b5fbb-dd25-4956-a36f-e3226a65f9c4)](https://listmonk.app)

Visit [listmonk.app](https://listmonk.app) for more info. Check out the [**live demo**](https://demo.listmonk.app).

## Installation

### Docker

The latest image is available on DockerHub at [`listmonk/listmonk:latest`](https://hub.docker.com/r/listmonk/listmonk/tags?page=1&ordering=last_updated&name=latest).
Download and use the sample [docker-compose.yml](https://github.com/knadh/listmonk/blob/master/docker-compose.yml).


```shell
# Download the compose file to the current directory.
curl -LO https://github.com/knadh/listmonk/raw/master/docker-compose.yml

# Run the services in the background.
docker compose up -d
```
Visit `http://localhost:9000`

See [installation docs](https://listmonk.app/docs/installation)

__________________

### Binary
- Download the [latest release](https://github.com/knadh/listmonk/releases) and extract the listmonk binary.
- `./listmonk --new-config` to generate config.toml. Edit it.
- `./listmonk --install` to setup the Postgres DB (or `--upgrade` to upgrade an existing DB. Upgrades are idempotent and running them multiple times have no side effects).
- Run `./listmonk` and visit `http://localhost:9000`

See [installation docs](https://listmonk.app/docs/installation)
__________________


## Developers
listmonk is free and open source software licensed under AGPLv3. If you are interested in contributing, refer to the [developer setup](https://listmonk.app/docs/developer-setup). The backend is written in Go and the frontend is Vue with Buefy for UI. 


## License
listmonk is licensed under the AGPL v3 license.
