# API overview

Written by the team-lead after each phase discussion. The frontend-developer reads this to know which endpoints exist and where to fetch data from. The formal contract is `api/openapi.yaml`; this file is the readable summary and must match it. If they differ, `api/openapi.yaml` wins and the team-lead fixes this file.

## Conventions

- **Paths:** domain endpoints live under `/api`. `/healthz` and `/ws` are at the root. In development the Vite dev server proxies `/api`, `/ws` and `/healthz` to the Go server (default `http://localhost:8080`). In production one Go server serves everything on one origin, so there is no CORS.
- **Format:** JSON, UTF-8.
- **Errors:** every error response has this shape. `code` is stable, snake_case and meant for code; `message` is meant for people.

```json
{ "error": { "code": "not_found", "message": "resource not found" } }
```

- **Unknown API paths:** `/api/<anything unknown>` returns a JSON 404 in the error shape above, never the HTML page. Other unknown GET paths return the SPA `index.html` (the frontend router shows its own 404 page).
- **Money:** integer cents plus a currency code (for example `price_cents: 1999`, `currency: "EUR"`).
- **Timestamps:** RFC 3339, UTC.
- **Auth (Phase 5):** JWT in an httpOnly cookie named `eia_session`. The frontend never reads it.
- **Shared constants:** values both sides must agree on (event names, cookie name) live in `app/shared/constants.json`.

## Endpoints

Status values: `planned` (agreed, not built), `built` (backend done), `verified` (tested by QA).

### GET /healthz
- Phase: 0
- Status: built (checked by hand on the live site, 2026-12-10; no automated QA test yet)
- Auth: public
- Response 200: `{ "status": "ok", "db": "ok" }`
- Response 503: `{ "status": "error", "db": "error" }` (the database ping failed)
- Used by: footer status in the layout ("API: ok"), deploy checks
- Tasks: B0.3, F0.4, T0.1, T0.3

<!--
Template for each endpoint:

### GET /api/example
- Phase: N
- Status: planned
- Auth: public | signed-in
- Query: `name` (type, required/optional), ...
- Response 200: `{ "field": "type" }`
- Errors: 400, 404, ...
- Used by: page or component that fetches it
- Tasks: B1.2, F1.3
-->
