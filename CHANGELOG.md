# Changelog

## DeftlyReach Enhancements (2026-12-23)

All new modules are licensed under **GNU AGPL-3.0-only** and authored by **Shivam Jaiswal / Deftly Solutions**. Derived from upstream `knadh/listmonk` commit `1c53af73702547ed11ece6f0fa71cc7aab85772d` (original author: Kailash Nadh).

### Added
- Forensic audit, baseline test record, and AGPL-3.0 compliance docs (`docs/`).
- Deliverability diagnostics: summary metrics, SMTP error classifier, provider health tracker, bounce classifier & store, SPF/DKIM/DMARC validator, queue health & backoff calculator (`internal/deftly/`).
- Consent & governance: consent evidence validation, suppression list enforcement, signed unsubscribe tokens, subscriber preferences, campaign approval state machine, automation duplicate-send guard, IANA timezone schedule normalization.
- Template diagnostics: HTML XSS/accessibility validator and static responsive layout scorer.
- Agency & security: RBAC roles, cross-org isolation, security headers middleware, token-bucket rate limiter, webhook replay guard, SSRF URL validator, secret-redacting audit log, SHA-256 backup manifest.
- Cross-module lifecycle integration test (`internal/deftly/integration_test.go`).
- Hardened Docker Compose deployment template (`docker-compose.deftlyreach.yml`).
