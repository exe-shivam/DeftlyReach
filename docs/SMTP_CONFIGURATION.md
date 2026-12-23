# SMTP & Domain Authentication Configuration

Configure SMTP pools in listmonk's `config.toml` or environment variables (never commit real SMTP passwords).

## Recommended DNS Records

- **SPF:** `v=spf1 include:_spf.your-provider.example ~all`
- **DKIM:** `v=DKIM1; k=rsa; p=<public-key>` (published at `<selector>._domainkey.<domain>`)
- **DMARC:** `v=DMARC1; p=quarantine; rua=mailto:dmarc@<domain>`

Use `deftly.ValidateDomainAuthRecords(spf, dkim, dmarc)` to verify TXT record syntax before sending.

## Credential Hygiene

- Store SMTP passwords in environment variables or secret managers.
- Audit log calls through `deftly.AuditLog` automatically redact `smtp_password`, `password`, `token`, `secret`, and `api_key`.
