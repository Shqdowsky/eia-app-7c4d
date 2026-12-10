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
| D10 | 0 | ~~Heroku (paid, container stack) instead of a free-tier host~~ Superseded by D25 | It was chosen to avoid cold starts. The owner moved to a free tier. |
| D11 | 0 | Generated seed data and placeholder images instead of real catalog data | No scraped catalog data. Eneba's brand assets are the exception: see D26. |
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
| D22 | 0 | ~~Placeholder brand `eia-app-7c4d`, not Eneba's name or logo~~ Superseded by D26 | The repository name is still `eia-app-7c4d`. |
| D23 | 0 | Design tokens are extracted from eneba.com (colors, sizes, spacing). The "no fonts, images, logos or text" part is superseded by D26 and D27 | eneba.com did not block automation, so no manual screenshots were needed. |
| D24 | 0 | YAML files (OpenAPI, CI) are indented with spaces, not tabs | YAML does not allow tabs for indentation. All other code uses tabs. |
| D25 | 0 | Hosting on Render (Docker web service) with Neon PostgreSQL, both on free tiers. `heroku.yml` is deleted | The owner decided against paid Heroku. This matches the assignment's "free-tier" wording. Trade-off: cold starts, because Render sleeps idle services and Neon suspends idle databases. `/healthz` allows 2 s for the database ping, so the first request after idle can return 503; the timeout may need to be raised. Use Neon's direct connection string, not the `-pooler` one: pgx prepared statements and goose locks do not work with transaction pooling. |
| D26 | 0 | The app uses Eneba's name, logo, favicon, touch icon, and the 404 page's text and artwork. The footer says it is a demo, not the real Eneba | Owner's request, so the demo looks like the real site. Risk accepted by the owner: a public site using a third party's trademark and artwork. Supersedes D22 and the "nothing copied" parts of D11 and D23. |
| D27 | 0 | The Metropolis font is bundled with the app through `@fontsource/metropolis` (weights 400, 600, 700, 800) | Owner's request; matches Eneba's typography. Replaces the "do not download fonts" rule of F0.2. |
| D28 | 0 | The Tailwind spacing step is 5 px, not 4 px | Eneba works on a 5 px rhythm; this makes Tailwind classes match its measurements. |
| D29 | 0 | Frontend dependencies pinned below the newest: React Router 7, jsdom 29, TypeScript 6 | Router 8 and jsdom 31 need Node 22.22 or later (local Node is 22.18), and typescript-eslint does not support TypeScript 7. |
| D30 | 0 | Phase 0 QA tasks T0.1 (health integration test), T0.2 (CI) and T0.3 (Playwright smoke) were not run. The owner checked the phase by hand | Phase 0 has almost no logic. Consequence: there is no CI yet, so no required checks and no "deploy after CI passes". T0.2 should be done early in Phase 1. |
| D31 | 0 | Code gets few comments: only where the main idea of an implementation is not obvious, otherwise none | Owner's rule for the agents. Replaces the plan's "short comments where Go differs from JS". |
| D32 | 0 | The backend has an extra package `internal/platform/server` (router, server, shutdown), and migrations use goose `NewProvider` instead of the global `goose.Up` | It keeps `main.go` tiny and lets the router be tested; the provider has no global state. |
| D33 | 0 | `.env.example` is not committed; the owner keeps a real git-ignored `.env`. New variables are listed in each phase discussion | The owner prefers one real file. The Dockerfile and `heroku.yml` need no example file. |
| D34 | 0 | A missing `/assets/*` file returns a JSON 404 instead of `index.html`; paths with `..` or a backslash return 404; non-GET/HEAD requests to static paths return 405 | Stops a broken asset link from silently serving HTML as JavaScript or CSS. |
| D35 | 0 | Known limit: the `fg-muted` color on the `surface` color is 3.7:1, below 4.5:1 for small text | Use `fg-secondary` on `surface`. To be fixed in the Phase 7 accessibility pass. |
