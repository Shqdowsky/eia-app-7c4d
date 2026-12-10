# Backend status

Written by the backend-developer. Add one row per task from `dev.docs/task-backend.md` when you start it, and update the row when you finish or get blocked.

Status values: `in progress`, `done`, `blocked`. Date format `YYYY-MM-DD`.

| Task | Status | What was done | Date | Notes |
|---|---|---|---|---|
| B0.1 | done | `go.mod`, tiny `cmd/server/main.go`, `internal/platform/config` (environment plus `.env` in development) and `internal/platform/logger` (JSON in production, text otherwise), with table-driven tests. | 2026-12-09 | `go vet`, `go build ./...`, `go test -count=1 ./...` pass; `gofmt -l .` clean. `go.mod` says Go 1.27.5, taken from the local toolchain. |
| B0.2 | done | `internal/platform/database`: `Connect`, `Migrate` and embedded `migrations/0001_init.sql` (`pg_trgm`). | 2026-12-09 | `TestMigrate` skips because `TEST_DATABASE_URL` is unset (no Postgres or Docker daemon here); it needs one run against a real database. Uses goose `NewProvider`, not `goose.Up`, so there is no global state. |
| B0.3 | done | `internal/platform/httpx` (helpers, middleware), `internal/platform/health`, and `internal/platform/server` (chi router, server timeouts, graceful shutdown on SIGINT and SIGTERM), with tests. | 2026-12-09 | `server` is a package the task did not name; it keeps `main.go` tiny and lets the router be tested. With an unreachable database the server logs a clear error, exits 1 and does not print the password. |
| B0.4 | done | `internal/platform/web`: static files with SPA fallback, with tests. | 2026-12-09 | A missing `/assets/*` file returns a JSON 404, not `index.html`. Paths with `..` or a backslash return 404. `/api`, `/ws` and `/healthz` never fall back. Non-GET/HEAD requests return 405. |
| B0.5 | done | `app/shared/constants.json`, `app/shared/README.md`, `internal/platform/constants` and a drift test against the JSON. | 2026-12-09 | Drift check verified by hand: changing `eia_session` to `eia_sessionX` fails the test, and it passes again after restoring. Run it with `-count=1`, because Go's test cache does not see files outside the module. |
| B0.6 | done | `build/package/Dockerfile`, `heroku.yml`, `.env.example`. | 2026-12-09 | Not built or tested: no Docker daemon, and `app/frontend` is still empty. Check that tags `golang:1.27-alpine` and `alpine:3.22` exist (else use `golang:1.27.5-alpine`). Expects `app/frontend/package.json`, `package-lock.json` and `npm run build` writing to `app/frontend/dist`, so F0.1 must match. Suggest a root `.dockerignore` (`node_modules`, `.git`, `ai-logs`); not created because the task does not name it. |

Notes column: test results (build, vet, test), shortcuts for `DECISIONS.md`, blockers, questions for the team-lead.
