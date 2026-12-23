# Campaign Approval Workflow

Implemented in `internal/deftly/approval.go`:

1. `draft` — Initial campaign state.
2. `in_review` — Submitted for peer/manager approval.
3. `approved` — Eligible to enter the production sending queue (`CanSend() == true`).
4. `rejected` — Returned with reviewer reason; cannot be sent.
5. `cancelled` — Emergency cancellation; blocks sending.

Backend guard: `CanSend()` returns `true` only when the campaign state is `approved`.
