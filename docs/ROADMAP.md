# DeftlyReach Roadmap

## Implemented (in `internal/deftly/` with unit & lifecycle tests)

- Deliverability summary metrics, SMTP error diagnostics, provider health tracking
- Bounce classification & per-domain bounce store
- SPF/DKIM/DMARC syntax diagnostics
- Queue health & exponential backoff calculation
- Consent evidence validation, suppression list enforcement, HMAC unsubscribe tokens, preference management
- Campaign approval state machine & backend send guard
- Email HTML XSS/accessibility validation & static responsive layout checks
- Event-triggered automation loop & duplicate-send guard
- IANA timezone schedule normalization
- Agency multi-org isolation, RBAC role permissions, security headers middleware, rate limiter, webhook replay guard, SSRF outbound URL validator, secret-redacting audit log, SHA-256 backup manifest

## Planned (Not Yet Wired Into Upstream UI/DB)

- Wire `internal/deftly` packages directly into upstream Echo v5 HTTP handlers and PostgreSQL migrations
- Admin dashboard UI panels for deliverability, consent evidence, and campaign approval queues
- Full Playwright E2E and Docker Compose CI verification with live PostgreSQL and Mailpit/SMTP mock
