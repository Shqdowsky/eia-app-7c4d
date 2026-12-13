# Phase 0: Foundation: handoff note

Branch `feature/phase-0-foundation`. Written by the team-lead on 2026-12-10.

## Goal

The live URL shows the app shell, and the frontend successfully calls the live `/healthz`.

## What changed

- **Backend** (`app/backend`): Go module, config from environment variables (plus `.env` in development), `slog` logging, pgx pool, embedded goose migrations run at start (`0001` enables `pg_trgm`), chi router, `GET /healthz` (database ping, 503 on failure), JSON error and panic handling, graceful shutdown, static serving of the built frontend with SPA fallback, shared constants with a drift test.
- **Frontend** (`app/frontend`): Vite, React, strict TypeScript, Tailwind v4, ESLint, Vitest. Router, layout shell (header, footer, home placeholder, 404 page), Redux Toolkit with RTK Query, "API: ok" status in the footer. Design tokens in `app/shared/styles/tokens.css` and `docs/design-notes.md`.
- **Deployment:** `build/package/Dockerfile`. Live on Render with Neon PostgreSQL. `heroku.yml` was removed.
- **Docs:** `api/openapi.yaml`, `dev.docs/`, `DECISIONS.md` (D1–D35), `status/`, `README.md`.

Commits so far: `b70a184` (backend), `b1ee222` (frontend). This note and the documentation updates are not committed yet.

## Acceptance criteria

| Criterion | Status |
|---|---|
| The live URL shows the app shell | Met. https://eia-app-7c4d.onrender.com/ returns the page. |
| The frontend calls the live `/healthz` | Met by hand. `GET /healthz` returns `{"status":"ok","db":"ok"}` (checked 2026-12-10, 0.8 s). The "API: ok" footer text was not checked in a browser by the team-lead. |
| Unknown `/api/*` returns a JSON 404 | Met. Checked on the live site. |
| Unknown client route returns the SPA page | Met. Checked on the live site. |
| CI pipeline (Phase 0 QA) | **Not met.** T0.2 was not run (D30). |

## Test results

As reported by the agents; the team-lead did not rerun them.

- Backend: `go vet`, `go build ./...` and `go test -count=1 ./...` pass; `gofmt` clean. `TestMigrate` skips without `TEST_DATABASE_URL`, so run it once against a real database to cover it.
- Frontend: lint, typecheck, 8 tests and the build pass. Checked in a browser at 1440 px and 390 px.
- QA tester: not run. T0.1 (health integration test), T0.2 (CI) and T0.3 (Playwright smoke) are open.

## Changes from the plan

- Code lives under `app/` (D3, D4).
- Render and Neon instead of Heroku (D25).
- Eneba's name, logo, favicon and 404 page text and artwork are used; Metropolis font is bundled (D26, D27).
- Few code comments (D31). No committed `.env.example` (D33).

## Open items for Phase 1

1. Run T0.2 (CI) first, so required checks and "deploy after CI passes" can be set up.
2. Raise the `/healthz` database ping timeout from 2 s to about 5 s, because a suspended Neon database can take longer to wake up (D25).
3. Use Neon's direct connection string, not the pooled one (D25).
4. Run `TestMigrate` once with `TEST_DATABASE_URL` set.
5. Accessibility: `fg-muted` on `surface` is 3.7:1 (D35).

## Suggested commit message

```
Phase 0: documentation, handoff note and hosting change

Record the move from Heroku to Render + Neon, remove heroku.yml,
add decisions D25-D35, the Phase 0 README and handoff note, and
the few-comments rule for the backend agent.
```

## Draft PR description

**Phase 0: Foundation** (`feature/phase-0-foundation` into `development`)

Sets up the base for all later phases: a Go API (config, logging, PostgreSQL with embedded migrations, `/healthz`, static serving with SPA fallback), a React + Tailwind app shell with RTK Query and a live API status in the footer, shared constants and design tokens, and a Docker image.

Live: https://eia-app-7c4d.onrender.com/ (Render + Neon). `/healthz` returns `{"status":"ok","db":"ok"}`.

Not done: QA tasks T0.1–T0.3 (including CI); the owner checked the phase by hand. See `DECISIONS.md` D25–D35 and `docs/phase-notes/phase-0-foundation.md` for changes from the plan and open items.
