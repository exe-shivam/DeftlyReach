# Security Baseline - `knadh/listmonk`

Audited against commit `1c53af73702547ed11ece6f0fa71cc7aab85772d` on **2026-12-23**.

## 1. Existing Controls (Preserved)

- PostgreSQL persistence with parameterized SQL via `sqlx` and `goyesql/v2`.
- Session storage (`zerodha/simplesessions/stores/postgres/v3`), OIDC (`coreos/go-oidc/v3`), and optional TOTP 2FA (`pquerna/otp`).
- URL signing (`internal/urlsign`) and temporary tokens (`internal/tmptokens`).
- ALTCHA bot protection (`altcha-lib-go/v2`).
- Existing `LISTMONK_*_FILE` secret-file support for Docker/Podman secrets.

## 2. Security Hardening Targets for DeftlyReach

- **SMTP & Secret Redaction:** Never expose SMTP passwords or API tokens in logs, diagnostics, or audit records (`internal/deftly/audit.go`, `internal/deftly/deliverability.go`).
- **Server-Side Suppression Enforcement:** Hard block sending to suppressed/unsubscribed/bounced recipients (`internal/deftly/consent.go`).
- **Campaign Approval Gate:** Enforce server-side check preventing unapproved campaigns from queueing (`internal/deftly/approval.go`).
- **Template HTML Safety:** Reject `<script>`, inline event handlers (`on*`), and `javascript:` URLs in admin/email templates (`internal/deftly/templates.go`).
- **Agency Tenant Isolation:** Strict server-side org/workspace checks denying cross-organization subscriber/campaign access (`internal/deftly/agency.go`, `internal/deftly/rbac.go`).
- **Webhook & SSRF Protection:** HMAC-SHA256 verification with 300 s replay window (`internal/deftly/webhook.go`) and private/loopback/metadata IP blocking (`internal/deftly/ssrf.go`).
- **HTTP Security Headers & Rate Limiting:** `X-Request-ID`, `nosniff`, `DENY`, `CORP`, `no-store` (`internal/deftly/middleware.go`) and sliding-window limiter (`internal/deftly/ratelimit.go`).
