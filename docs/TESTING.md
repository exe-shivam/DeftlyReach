# Testing Guide & Status

## Commands

```bash
go vet ./...
go test ./...
go test -v ./internal/deftly/...
```

## Verified Results

- `go vet ./...`: **PASS** (exit `0`)
- `go test -v ./internal/deftly/...`: **PASS** (25/25 unit & lifecycle integration tests passed)
- Upstream Go test packages (`cmd`, `internal/bounce/mailbox`, `internal/i18n`, `internal/manager`, `internal/subimporter`, `internal/throttle`, `internal/tmptokens`, `internal/urlsign`, `models`): **PASS** (exit `0` on baseline run)

## Not Executed Locally

- Live PostgreSQL integration tests (requires running Postgres instance)
- Playwright E2E browser tests (requires built frontend & browser dependencies)
- Live SMTP delivery tests / Docker Compose clean-install test (no Docker daemon in environment)
