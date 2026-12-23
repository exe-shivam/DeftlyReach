# DeftlyReach Security Model

## Implemented Safeguards (`internal/deftly/`)

- **SSRF protection (`ssrf.go`):** Rejects non-HTTP(S) schemes, loopback (`127.0.0.0/8`, `::1`), RFC 1918 private ranges, link-local/cloud metadata (`169.254.0.0/16`), and unspecified addresses on outbound webhook URLs.
- **Webhook replay protection (`webhook.go`):** Constant-time HMAC-SHA256 verification paired with configurable timestamp skew window.
- **Audit secret redaction (`audit.go`):** Automatically redacts `password`, `smtp_password`, `secret`, `token`, and `api_key` keys from structured audit metadata.
- **Security headers (`middleware.go`):** Sets `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, and `Content-Security-Policy` headers.
- **Rate limiting (`ratelimit.go`):** Per-key token-bucket limiter to mitigate API/subscription endpoint abuse.
- **Template XSS validation (`templates.go`):** Flags `<script>` tags, inline `on*=` event handlers, and `javascript:` URIs.
- **Cross-organization isolation (`agency.go` & `rbac.go`):** Explicit org-ID enforcement and role-based permission checks.
- **Signed unsubscribe tokens (`unsubscribe.go`):** HMAC-SHA256 tokens verified with constant-time comparison.
- **Suppression enforcement (`suppression.go`):** Hard-blocks sending to suppressed email addresses.
- **Backup integrity (`backup_manifest.go`):** SHA-256 verification detects corrupted or tampered database backups.

## Residual Risks & Limitations

- Static HTML checks in `templates.go` are defense-in-depth and do not replace strict HTML sanitization at render time.
- `internal/deftly` modules are currently standalone Go packages; wiring them into every upstream Echo route handler and PostgreSQL persistence table is tracked in `docs/ROADMAP.md`.
- Always deploy behind a TLS-terminating reverse proxy and rotate SMTP/API credentials regularly.
