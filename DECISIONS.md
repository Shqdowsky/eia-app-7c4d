# Decisions

Every decision, shortcut and cut scope, with a short reason. Written by the team-lead. Agents report shortcuts in their status files; the team-lead adds them here.

| # | Phase | Decision | Why |
|---|---|---|---|
| D1 | 0 | Go instead of PHP; REST instead of GraphQL | Go is the chosen backend language. REST fits the simple resource-style endpoints here and is easy to explain and test. |
| D2 | 0 | Standard Go project layout with `internal/` only, no `pkg/` | Nothing in this project is meant to be reused by other projects, and `internal/` makes the compiler enforce that. |
| D3 | 0 | Code lives under `app/` (`backend`, `frontend`, `testing`, `shared`) instead of the plan's `cmd/`, `internal/`, `web/`, `test/` at the root | The owner wants each agent to work in its own folder plus `shared`. The Go module is `app/backend` (`github.com/Shqdowsky/eia-app-7c4d/app/backend`). Root-level files stay at the root: `api/openapi.yaml`, Dockerfile, `heroku.yml`, docs. |
| D4 | 0 | `app/shared/` holds only plain data and styles (`constants.json`, `styles/tokens.css`) | Go cannot import files outside its module and TypeScript cannot share code with Go. Go keeps its own constants and a test fails if they drift from `constants.json`; no code generation. |
| D5 | 0 | Modular monolith with independent homepage modules instead of real microservices | One deployable and one database keep it simple. Homepage blocks have their own endpoints, so they could be split later. |
| D6 | 0 | Single origin: the Go server serves the API, the WebSocket and the built SPA | No CORS, first-party cookies in every browser, simple WebSocket handshake. |
| D7 | 0 | JWT (HS256) in an httpOnly cookie; 24 h expiry; no refresh and no revocation | JavaScript cannot read the token, and browsers cannot set headers on a WebSocket handshake. A stateless JWT cannot be revoked early; the extension would be short-lived access tokens plus a rotating refresh token stored hashed in the database. |
| D8 | 0 | RTK Query for server state; the WebSocket sends only invalidation events | One place for server data and tag-based refetching; the database stays the single source of truth. |
| D9 | 0 | Simulated payments behind a `PaymentProvider` interface | No real money; the interface lets a real provider be added later. |
| D10 | 0 | Heroku (paid, container stack) instead of a free-tier host | No cold starts. The same container also runs on free hosts. This differs from the assignment's "free-tier" wording. |
| D11 | 0 | Generated seed data and placeholder images instead of real catalog data | No scraped assets; nothing copied from Eneba. |
| D12 | 0 | Git and GitHub are handled manually by the owner; agents write status files and handoff notes | Owner control of history. A hook blocks mutating `git` and `gh` commands. |
| D13 | 0 | `log/slog` from the standard library for logging | Structured logging without a dependency. |
| D14 | 0 | Config from environment variables; `godotenv` loads `.env` in development only | Simplest approach for someone coming from `process.env`; Heroku sets real variables. |
| D15 | 0 | Migrations run automatically at server start | One instance, so no race between instances. Heroku release-phase migrations are the alternative if it ever scales out. |
| D16 | 0 | Migration `0001` enables `pg_trgm` already in Phase 0 | If Heroku Postgres refuses the extension, we learn it now, not in Phase 3. |
| D17 | 0 | `/healthz` pings the database and returns 503 when it fails | A successful frontend call then also proves the database connection. |
| D18 | 0 | The Go server serves the folder in `WEB_DIR` from the filesystem instead of `go:embed` | `go:embed` cannot reach `app/frontend` from the Go module; the Dockerfile copies the build output into the image. |
| D19 | 0 | Tailwind CSS v4 with the Vite plugin; tokens as CSS custom properties mapped in `@theme` | Fewer config files and one place for design values. |
| D20 | 0 | No TypeScript type generation from `openapi.yaml` yet; types are written by hand | Only one endpoint exists. Revisit in Phase 1. |
| D21 | 0 | No `docker-compose.yml`; developers use their own local PostgreSQL | The owner has a local PostgreSQL and no Docker. `.env.example` documents `DATABASE_URL` and `TEST_DATABASE_URL`. |
| D22 | 0 | Placeholder brand `eia-app-7c4d` (the repository name), not Eneba's name or logo | The app is Eneba-style, not an imitation of the real site. The name can be changed in one place later. |
| D23 | 0 | Design tokens are extracted from eneba.com; fonts, images, logos and text are not copied | Tokens (colors, sizes, spacing) are style values, not assets. If the site blocks automation the owner supplies screenshots. |
| D24 | 0 | YAML files (OpenAPI, CI) are indented with spaces, not tabs | YAML does not allow tabs for indentation. All other code uses tabs. |
