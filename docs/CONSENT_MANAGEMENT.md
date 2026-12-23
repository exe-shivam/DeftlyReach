# Consent and Compliance Management

DeftlyReach emphasizes permission-based mailing lists:

- **Consent evidence (`consent.go`):** Requires non-empty subscriber email, explicit consent source, timestamp, and rejects disallowed sources such as purchased lists.
- **Suppression list (`suppression.go`):** Blocks suppressed addresses from campaign dispatch with explicit suppression reasons (`hard_bounce`, `complaint`, `manual`, `unsubscribe`).
- **Unsubscribe tokens (`unsubscribe.go`):** Generates and verifies HMAC-SHA256 unsubscribe tokens in constant time.
- **Preferences (`preferences.go`):** Stores explicit per-subscriber topic/list opt-ins.

> **Legal disclaimer:** Technical controls help implement permission-based workflows, but they do not constitute legal advice or guarantee compliance with GDPR, CAN-SPAM, CASL, or regional regulations. Review your practices with qualified counsel.
