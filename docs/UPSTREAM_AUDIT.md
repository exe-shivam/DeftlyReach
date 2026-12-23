# Upstream Forensic Audit - `knadh/listmonk`

- **Upstream Repository:** `https://github.com/knadh/listmonk`
- **Original Author:** Kailash Nadh (`knadh`)
- **Audited Commit SHA:** `1c53af73702547ed11ece6f0fa71cc7aab85772d`
- **Import Note:** Cloned with `--depth=1` after a full-history clone timed out on network transfer.
- **License:** GNU Affero General Public License v3.0 (`AGPL-3.0`)
- **Audit Date:** 2026-12-23

## 1. Architecture Overview

Upstream listmonk is a high-performance single-binary Go + PostgreSQL newsletter and mailing-list manager:

| Package / Directory | Responsibility |
|---|---|
| `cmd/` | Echo v5 HTTP server, admin/public routes, campaign/subscriber/list/template/media/bounce/user/role/settings handlers, MCP server |
| `internal/core/` | Core domain logic for campaigns, subscribers, subscriptions, lists, templates, bounces, analytics, roles, users, settings |
| `internal/manager/` | Concurrent campaign sending queue & worker pool (`manager.go`, `message.go`, `pipe.go`) |
| `internal/messenger/` | SMTP (`smtppool/v2`) and HTTP postback messengers |
| `internal/bounce/` | Bounce processing (mailbox POP3/IMAP and provider webhooks) |
| `internal/auth/` | Auth, sessions (`simplesessions/v3`), OIDC (`go-oidc/v3`), 2FA/TOTP (`pquerna/otp`) |
| `internal/migrations/` | PostgreSQL schema migrations (`v0.4.0` through `v7.0.0`) |
| `internal/subimporter/` | Bulk CSV/ZIP subscriber importer |
| `internal/throttle/` | Sending rate throttler |
| `internal/tmptokens/` & `internal/urlsign/` | Temporary tokens & HMAC-signed URLs |
| `internal/captcha/` | ALTCHA proof-of-work captcha |
| `i18n/` | Multi-language translation bundles |

## 2. Identified Gaps & Extension Opportunities for DeftlyReach

1. **Deliverability Command Center:** Needs provider-level error classification, bounce/complaint rate thresholds, queue health summaries, and SPF/DKIM/DMARC DNS record validation helpers.
2. **Consent & Compliance Engine:** Needs structured consent evidence records, double opt-in proof tracking, server-side suppression enforcement, retention policy checks, and CSV/JSON consent export sanitization.
3. **Campaign Approval Workflow:** Needs draft-review state machine, reviewer role enforcement, emergency cancellation, and backend guard preventing unapproved campaigns from entering the sending queue.
4. **Template Studio & Validation:** Needs responsive email HTML validator, script/XSS safety checks, accessibility checks (alt text, lang attribute, contrast hints), and template versioning.
5. **Email Automation Safeguards:** Needs event-triggered campaign dispatch rules with loop prevention, event replay protection, and duplicate-send idempotency keys.
6. **Agency Multi-Organization Isolation:** Needs organization/workspace isolation, RBAC policy engine, invitations, campaign ownership, and cross-org subscriber access denial.
7. **Security, Rate Limiting & Hardened Deployment:** Needs defensive HTTP security headers middleware, sliding-window API rate limiter, webhook HMAC replay guard, SSRF URL validator, secret-redacted audit logger, and hardened Docker Compose stack.
