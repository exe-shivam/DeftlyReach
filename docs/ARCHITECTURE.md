# DeftlyReach Architecture

DeftlyReach preserves the upstream **listmonk** Go backend, Echo v5 HTTP layer, PostgreSQL storage, and `smtppool/v2` sending engine, while layering modular, AGPL-3.0-licensed operational packages under `internal/deftly/`.

## Layer Overview

- **Upstream core (`cmd/`, `internal/manager/`, `internal/bounce/`, `models/`):** Subscriber management, campaign scheduling, template rendering, SMTP pooling, bounce mailboxes, OIDC/OTP/session auth.
- **Deliverability (`internal/deftly/`):**
  - `deliverability.go`: Throughput, bounce, complaint, and error-rate summaries.
  - `smtp_diagnostics.go`: Actionable SMTP error classification and guidance.
  - `smtp_health.go`: Thread-safe per-provider health state (`healthy`, `degraded`, `down`).
  - `bounce_classifier.go` & `bounce_store.go`: Hard/soft/complaint bounce classification and per-domain aggregation.
  - `domain_auth.go`: SPF, DKIM, and DMARC TXT record presence/syntax validation.
  - `queue_health.go`: Queue depth diagnostics and capped exponential backoff calculation.
- **Consent & Governance:**
  - `consent.go`: Opt-in evidence validation (blocks purchased lists).
  - `suppression.go`: Server-side suppression list blocking before dispatch.
  - `unsubscribe.go`: HMAC-SHA256 signed unsubscribe tokens.
  - `preferences.go`: Subscriber topic/channel preference updates.
  - `approval.go`: Multi-state campaign approval workflow (`draft` → `in_review` → `approved` / `rejected` / `cancelled`).
  - `automation.go`: Event-triggered campaign loop and duplicate-send guards.
  - `timezone.go`: IANA timezone-aware schedule normalization.
- **Templates & Safety:**
  - `templates.go`: Email HTML XSS and accessibility validator.
  - `templates_responsive.go`: Static mobile responsiveness diagnostics (viewport, `@media`, fluid `max-width`).
- **Agency, Security & Operations:**
  - `rbac.go`: Role-based permission checks (`owner`, `admin`, `reviewer`, `editor`, `viewer`).
  - `agency.go`: Cross-organization tenant isolation checks.
  - `middleware.go`: Security headers middleware.
  - `ratelimit.go`: Token-bucket API rate limiter.
  - `webhook.go`: HMAC signature verification with timestamp replay protection.
  - `ssrf.go`: Outbound webhook URL SSRF validation (blocks loopback, private, link-local, metadata IPs).
  - `audit.go`: Structured audit log with automatic secret/SMTP password redaction.
  - `backup_manifest.go`: SHA-256 backup manifest generation and verification.

## Integration Boundary

The `internal/deftly` modules are designed as self-contained, testable building blocks with zero changes to upstream database schemas or breaking changes to existing listmonk HTTP routes. They can be incrementally wired into Echo route handlers and campaign manager hooks without destabilizing upstream upgrades.
