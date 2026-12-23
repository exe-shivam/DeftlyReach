# Email Templates

DeftlyReach adds two static template diagnostic modules:

- **`internal/deftly/templates.go` (`ValidateEmailTemplate`):** Flags empty templates, `<script>` tags, inline `on*=` event handlers, `javascript:` URIs, missing `<img alt="...">` attributes, and missing `<html lang="...">`.
- **`internal/deftly/templates_responsive.go` (`CheckResponsiveLayout`):** Scores templates on `<meta name="viewport">`, `@media` queries, avoidance of fixed widths ≥ 1000px, and fluid `max-width` usage.

> **Note:** Browser rendering and static HTML checks do **not** guarantee identical rendering across email clients (Outlook, Gmail, Apple Mail). Always test with real email clients before mass campaigns.
