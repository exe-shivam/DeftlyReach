# Baseline Test Results

**Repository:** `DeftlyReach` (derived from `https://github.com/knadh/listmonk`)  
**Upstream Commit:** `1c53af73702547ed11ece6f0fa71cc7aab85772d`  
**Go Version:** `go1.27.5 darwin/arm64` (`go.mod` specifies `go 1.27.3`)

## Baseline Commands Executed

| Command | Exit Code | Result |
|---------|-----------|--------|
| `go vet ./...` | `0` | PASS (no issues) |
| `go test ./...` | `0` | PASS — all 9 upstream packages with tests (`cmd`, `internal/bounce/mailbox`, `internal/i18n`, `internal/manager`, `internal/subimporter`, `internal/throttle`, `internal/tmptokens`, `internal/urlsign`, `models`) passed |

## Environment Limitations

- Docker daemon / live PostgreSQL instance was not run in this environment.
- Upstream Playwright E2E suite was not executed locally.
- Live SMTP delivery was not executed; tests use deterministic local logic/assertions.
