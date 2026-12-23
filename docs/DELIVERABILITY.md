# Deliverability Command Center

DeftlyReach provides deterministic diagnostics for SMTP delivery operations under `internal/deftly/`:

- **Summary metrics (`deliverability.go`):** Computes bounce rate, complaint rate, and error rate from raw counters.
- **SMTP error diagnostics (`smtp_diagnostics.go`):** Classifies 4xx/5xx/auth/TLS/timeout errors with operator remediation steps.
- **Provider health (`smtp_health.go`):** Tracks per-provider accepted vs failed sends (`healthy`, `degraded` at ≥10% failure, `down` at ≥50% failure).
- **Bounce classification & storage (`bounce_classifier.go`, `bounce_store.go`):** Separates hard bounces, soft bounces, and spam complaints, and aggregates per recipient domain.
- **Domain auth diagnostics (`domain_auth.go`):** Checks SPF (`v=spf1`), DKIM (`v=DKIM1`), and DMARC (`v=DMARC1`) TXT record syntax.
- **Queue health (`queue_health.go`):** Reports queue backlog thresholds and computes bounded exponential retry delays.

> **Important:** SMTP `250 OK` acceptance indicates only that the receiving server accepted the message for relay. It does **not** guarantee inbox placement.
