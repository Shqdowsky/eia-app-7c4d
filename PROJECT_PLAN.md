# Eneba Marketplace — Project Plan

Internship assignment: a marketplace web app in Eneba's style. This plan is the working brief for the team-lead agent and its sub-agents (`backend-developer`, `frontend-developer`, `qa-tester`).

---

## 1. Goals and principles

- Deliver every part required by the assignment: **Store, Homepage, Search, Product page, Checkout, Authentication, Eneba styling**.
- **Depth over breadth.** Go deepest on checkout (safe key delivery + live cart sync), search (typo tolerance) and styling. Keep the rest simple but complete.
- **Every phase is a vertical slice:** backend + frontend + tests, deployed and demoable at the end of the phase.
- **Everything must be explainable.** The owner is a developer with a JS/TS/React background who recently learned Go. Prefer simple, idiomatic, readable Go. No clever abstractions. Add short comments where Go differs from what a JS developer would expect.
- **Shortcuts are allowed but must be recorded** in `DECISIONS.md` with a one-to-two line justification.
- **No real money, no scraped assets.** Seed data and images are generated or placeholders. Do not copy Eneba's images, logos or text.
- **Agents never touch git or GitHub.** The owner does all branching, commits, pushes, PRs, merges and tags manually (see §4).

## 2. Tech stack

| Layer | Choice |
|---|---|
| Frontend | React + Vite + TypeScript, Tailwind CSS, React Router |
| Frontend state | Redux Toolkit with **RTK Query** for all server data (tag-based invalidation). Plain slices only for client-only UI state. Do not add TanStack Query. |
| Backend | Go, `chi` router, `pgx`, plain SQL (optionally `sqlc`), `goose` migrations, `golang-jwt/jwt/v5`, WebSocket via `coder/websocket` or `gorilla/websocket` |
| Database | PostgreSQL (`pg_trgm` extension for search) |
| Auth | Email + password (bcrypt); **JWT** (HS256) carried in an httpOnly cookie |
| Payments | Fully simulated behind a `PaymentProvider` interface |
| Testing | Go `testing` (table-driven + DB integration tests), Vitest/RTL for components, Playwright for end-to-end |
| Hosting | Single Heroku app (container stack) + Heroku Postgres |

## 3. Architecture

**Modular monolith, REST API, one Postgres database, one deployable.**

- The Go server serves the **REST API under `/api/*`**, the **WebSocket at `/ws`**, and the **built React app** as static files (with fallback to `index.html` for client-side routes).
- Single origin means no CORS, first-party cookies in every browser, and a simple WebSocket handshake.
- Locally, the Vite dev server proxies `/api` and `/ws` to the Go server, so the two sides are developed separately.
- **Homepage blocks** are independent backend modules with their own endpoints and tables. The frontend renders only what they return; each block loads, fails and renders empty on its own. Nothing is hardcoded in the frontend. In the write-up, justify this as "service boundaries inside a monolith; trivially splittable later".

### Go project layout

The layout follows the community-standard Go project layout (`cmd`, `internal`, `api`, `web`, `build`, `test`, `docs`, `scripts`).

Rules:

- **`/cmd/<app>`:** one directory per executable, named after the executable. `main.go` stays tiny: load config, wire dependencies, start the server. No business logic.
- **`/internal`:** all application code lives here, so the Go compiler enforces that nothing outside the module can import it. Nothing in this project is meant to be reused by other projects, so **there is no `/pkg`** (record this in `DECISIONS.md`).
- **One package per domain** under `/internal` (`catalog`, `search`, `home`, `auth`, `cart`, `orders`, `payment`, `realtime`). Each contains `handler.go` (HTTP), `service.go` (business rules), `repository.go` (SQL) and `*_test.go`. Dependencies point one way: handler → service → repository. Domain packages do not import each other's handlers or repositories; they talk through small interfaces defined where they are used.
- **`/internal/platform`:** shared technical plumbing (config, database connection and migrations, HTTP helpers, logger). No business rules.
- **`/api`:** the OpenAPI spec (`openapi.yaml`) is the API contract and the single source of truth for backend and frontend. Optionally generate TypeScript types from it.
- **`/web`:** the React application (the layout's slot for SPAs).
- **`/test`:** end-to-end tests (Playwright) and test data.
- **`/build/package`:** the Dockerfile. `heroku.yml` must stay in the repository root and point at it.
- **`/docs`:** design notes and per-phase notes. **`/scripts`:** helper scripts (build, seed, log export).
- **Do not create:** `/src`, `/vendor` (the module proxy is enough), `/pkg`.

### Live cart sync (WebSocket)

- Pattern: **push a tiny invalidation event, refetch the truth from Postgres.** The socket never carries cart data.
- Event shape: `{ "type": "cart.invalidated" }` (later also `orders.invalidated`).
- Triggers: cart changed in another tab or device, offer price/stock changed, checkout completed.
- Go side: in-process hub (`internal/realtime`) mapping `userID → connections`; services call `hub.Notify(userID, event)` after a successful DB commit. The WebSocket handshake authenticates with the same JWT cookie. Ping every ~25 s (Heroku closes idle connections at 55 s).
- Frontend: one socket opened after login, reconnect with backoff, and on every (re)connect call `api.util.invalidateTags([...])` because events may have been missed.
- Scaling note for the write-up: with more than one instance, use Postgres `LISTEN/NOTIFY` or Redis pub/sub.

## 4. Repository, branches and git workflow

Single monorepo:

```
/
├── api/
│   └── openapi.yaml          # API contract (source of truth)
├── build/
│   └── package/Dockerfile
├── cmd/
│   ├── server/main.go        # small main: config, wiring, start
│   └── seed/main.go          # seed data loader
├── docs/
│   ├── design-notes.md       # Eneba design tokens and component notes
│   └── phase-notes/          # one handoff note per phase (see below)
├── internal/
│   ├── platform/             # config, database (+ embedded migrations), httpx, logger
│   ├── auth/
│   ├── catalog/
│   ├── search/
│   ├── home/
│   ├── cart/
│   ├── orders/
│   ├── payment/
│   └── realtime/             # WebSocket hub
├── scripts/
├── test/
│   └── e2e/                  # Playwright
├── web/                      # React + TS app
├── ai-logs/                  # full agent conversation logs (see §6)
├── .env.example
├── DECISIONS.md
├── PROJECT_PLAN.md
├── README.md
├── go.mod
└── heroku.yml
```

Branches (managed by the owner):

```
main           ← final release only
development    ← integration branch, deployed to Heroku
feature/phase-N-<name>   ← one branch per phase
```

**Who does what with git:**

- **The owner does everything:** creating and switching branches, commits, pushes, PRs, merges, tags and the Heroku deploy settings.
- **Agents must not run any git command that changes anything** (`add`, `commit`, `push`, `checkout`, `switch`, `branch`, `merge`, `rebase`, `reset`, `stash`, `tag`, and the `gh` CLI). Read-only commands (`git status`, `git diff`, `git log`) are fine. Agents never create branches or PRs.
- Before each phase, the owner switches to that phase's `feature/phase-N-<name>` branch. Agents assume they are already on it and just edit files.
- At the end of each phase the **team-lead writes `docs/phase-notes/phase-N-<name>.md`**: what changed, acceptance criteria status, test results, a suggested commit message (or messages) and a draft PR description. The owner copies from it when committing. The owner writes the actual commit messages, so no commit-message convention is imposed on the agents.

Flow:

- Each phase branch starts from the latest `development`.
- When a phase's acceptance criteria and tests pass, the owner opens a PR into `development` and merges it with a merge commit (`--no-ff`), then tags the result `phase-N-<name>`.
- `development` is protected with a required CI check, and auto-deployed to Heroku (wait for CI) from the first phase onward, so deployment problems surface early.
- `main` receives **only the final merge** once all phases are done. Then tag `v1.0` and point Heroku auto-deploy at `main`.
- Agents working in the same phase share one working tree. They stay in their own areas (backend: `cmd/`, `internal/`; frontend: `web/`; QA: `test/`, `*_test.go`). Shared files (`api/openapi.yaml`, migrations) have one owner per phase. If two agents would edit the same file, run them one after another instead of in parallel.
- `.env` is git-ignored; `.env.example` is committed. Secrets (including `JWT_SECRET`) are never printed, logged or committed.

## 5. Agent roles and phase workflow

| Agent | Responsibility |
|---|---|
| **team-lead** (orchestrator) | Reads this plan, writes the phase brief and API contract, delegates, reviews, writes the phase handoff note, updates `DECISIONS.md` and `timeline.md` |
| **backend-developer** | Go code, migrations, seed data, API handlers, backend tests |
| **frontend-developer** | React/TS UI, RTK Query endpoints, styling, component tests |
| **qa-tester** | Integration and Playwright tests, bug reports back to the owning agent (does not silently fix) |

Per-phase loop:

1. Team-lead writes the phase brief: goal, API contract (added to `api/openapi.yaml`), acceptance criteria.
2. Backend and frontend build against the contract (the frontend may mock the API until the backend is ready).
3. QA writes and runs tests, and reports failures.
4. Fix and re-test until the acceptance criteria are met.
5. Team-lead updates `DECISIONS.md` and `ai-logs/timeline.md`, writes the phase handoff note, and tells the owner the phase is ready for commit, PR and merge.

## 6. AI usage logging (required deliverable)

The full conversations (prompts and responses) must be submitted.

```
ai-logs/
├── README.md                  # how logs were produced; which agent did what
├── 00-planning-claude-chat.md # planning chat (exported manually)
├── 00-orchestrator.md         # main session
├── backend-developer.md
├── frontend-developer.md
├── qa-tester.md
├── timeline.md                # one line per task: time, agent, task, outcome
└── raw/                       # raw session transcripts converted to markdown at the end
```

- Each agent definition (`.claude/agents/*.md`) must contain the rule: *at the end of every task, append the full task prompt received and the complete response and actions, verbatim and timestamped, to `ai-logs/<agent-name>.md`. Do not summarise.*
- Add a hook (e.g. on subagent stop) that appends to the log automatically, so logging does not depend on the agent remembering.
- Label tasks consistently (`Task #12 → backend-developer`) so the timeline and logs cross-reference.
- Before the owner pushes, check logs for secrets (API keys, DB URLs, JWT secret).

## 7. Data model (initial)

- `users` (id, email unique, password_hash, created_at)
- `sellers` (id, name, rating)
- `products` (id, slug unique, name, description, platform, region, genre, cover_url, release_date, created_at)
- `offers` (id, product_id, seller_id, price_cents, currency, stock_count, active)
- `license_keys` (id, offer_id, key_value, status [available | reserved | sold], order_item_id nullable, sold_at)
- `carts` (id, user_id unique) and `cart_items` (id, cart_id, offer_id, quantity)
- `orders` (id, user_id, total_cents, status, payment_ref, created_at)
- `order_items` (id, order_id, offer_id, price_cents, license_key_id)
- `banners` (id, title, subtitle, image_url, link_url, position, active)
- Indexes: GIN trigram index on `products.name`; indexes on `offers(product_id)`, `products(platform, region)`, `license_keys(offer_id, status)`.
- Migrations live in `internal/platform/database/migrations` and are embedded into the binary (`go:embed`).

## 8. Phases and features

### Phase 0 — Foundation (`feature/phase-0-foundation`)

- **Backend:** Go module and the layout from §3/§4; small `cmd/server/main.go`; chi router, env config, Postgres connection, goose migrations (embedded), `/healthz`, JSON and error helpers, structured logging, static file serving with SPA fallback.
- **Frontend:** `web/` with Vite + React + TS + Tailwind, router, RTK Query base API, layout shell (header, footer).
- **Contract:** initial `api/openapi.yaml` (health endpoint), optionally TypeScript types generated from it.
- **Shared:** Eneba design tokens (colors, typography, spacing, component notes) extracted via Playwright from eneba.com into `web/src/styles/tokens.css` and `docs/design-notes.md` (if the site cannot be reached, the owner supplies the information manually). `build/package/Dockerfile`, root `heroku.yml`, `.env.example`.
- **Owner-only (not agents):** create `development`, branch protection, Heroku app + Postgres, auto-deploy from `development`.
- **QA:** CI pipeline (Go tests, frontend lint + build, Playwright smoke test).
- **Done when:** the live URL shows the app shell and the frontend successfully calls the live `/healthz`.

### Phase 1 — Catalog and Store (`feature/phase-1-catalog-store`)

- **Backend:** `catalog` package; migrations and `cmd/seed` for products, sellers and offers (~150 generated products, 3–5 offers each); `GET /api/products` with filters (platform, region, price range, genre), sorting (price, popularity, newest) and pagination; `GET /api/filters` for available filter values.
- **Frontend:** Store page with filter sidebar, sort control, product grid, pagination; filter state kept in the URL query string.
- **QA:** table-driven tests for the filter/sort query builder; Playwright: apply a filter → list changes → URL updates.
- **Done when:** the whole seeded catalog can be browsed and filtered on the live site.

### Phase 2 — Product page with offers (`feature/phase-2-product-page`)

- **Backend:** `GET /api/products/{slug}` with details and offers sorted by price (seller name, rating, stock).
- **Frontend:** product page with cover, description, platform/region badges, offers comparison list, and "add to cart" buttons (inert until Phase 6).
- **QA:** unknown product → 404, offer ordering, out-of-stock rendering.
- **Done when:** any product opens from the Store and sellers can be compared.

### Phase 3 — Search (`feature/phase-3-search`)

- **Backend:** `search` package; `pg_trgm` extension + GIN index; `GET /api/search?q=` ranked (prefix match first, then trigram similarity); `GET /api/search/suggest?q=` for autocomplete.
- **Frontend:** header search bar on every page with debounced suggestions dropdown and keyboard navigation; search results page; Store name search reuses the same endpoint.
- **QA:** typo cases (e.g. "wtcher" finds "The Witcher"), partial names, empty results; Playwright: type → pick suggestion → land on product.
- **Done when:** a typo in the header search still finds the right product.

### Phase 4 — Homepage blocks (`feature/phase-4-homepage`)

- **Backend:** `home` package with independent modules and endpoints: `/api/home/banners`, `/api/home/best-sellers` (computed from sales, seeded fake sales plus fallback), `/api/home/deals` (discounted offers), optionally `/api/home/new-releases`.
- **Frontend:** homepage composed of independent blocks, each fetching its own data with its own loading, error and empty states; nothing hardcoded.
- **QA:** endpoint shape tests; Playwright: make one block's endpoint fail and verify the rest of the page still renders.
- **Done when:** the landing page is built entirely from API data.

### Phase 5 — Authentication with JWT (`feature/phase-5-auth`)

- **Backend (`auth` package):**
  - `POST /api/auth/register`, `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/me`.
  - Passwords hashed with bcrypt; generic "invalid credentials" error (no user enumeration).
  - On login, issue a **JWT** (HS256, library `golang-jwt/jwt/v5`) with claims `sub` (user id), `iat`, `exp` (24 h). Signed with `JWT_SECRET` from the environment (at least 32 random bytes, never committed).
  - The token is delivered in an **httpOnly, `Secure`, `SameSite=Lax` cookie**. Why a cookie and not an `Authorization` header in JS: the app is single-origin, JavaScript cannot read the token (XSS-resistant), and browsers cannot set custom headers on a WebSocket handshake.
  - Auth middleware: reads the cookie, **pins the signing algorithm to HS256** (rejects `none` and any other algorithm), verifies signature and expiry, puts the user id in the request context. The same validation protects `/ws`.
  - Logout clears the cookie. Known limitation: a stateless JWT cannot be revoked before it expires (record in `DECISIONS.md`; optional extension: short-lived access token plus rotating refresh token stored hashed in the DB).
  - CSRF defence: `SameSite=Lax`, JSON-only state-changing endpoints, and an `Origin` header check on state-changing requests.
  - Rate limiting on register and login.
- **Frontend:** login and register forms with validation and error messages; auth state via RTK Query (`/api/me`); header state (signed in/out); protected routes redirecting to login and returning to the original page. The frontend never touches the token.
- **QA:** duplicate email, wrong password, missing cookie → 401, **expired token → 401, tampered signature → 401, `alg: none` token → 401**; Playwright: register → login → protected-route redirect flow → logout.
- **Done when:** `/checkout` and `/orders` are inaccessible while signed out, and the JWT edge cases above are covered by tests.

### Phase 6 — Cart, checkout, key delivery, live sync (`feature/phase-6-cart-checkout`) — the deep phase

- **Backend:**
  - `cart` package: cart endpoints (get, add, update quantity, remove).
  - `payment` package: `PaymentProvider` interface with a simulated implementation (including a "failing test card" case).
  - `orders` package: `POST /api/checkout` runs one transaction that reserves keys with `SELECT … FOR UPDATE SKIP LOCKED`, runs the payment, marks keys sold and writes the order; rolls back and releases keys on payment failure. `GET /api/orders` and `GET /api/orders/{id}` return delivered keys.
  - `realtime` package: WebSocket hub, `/ws` endpoint (JWT-cookie-authenticated, origin-checked, ping/pong), `cart.invalidated` / `orders.invalidated` events emitted after commits.
- **Frontend:** cart drawer/page; checkout page with simulated payment form; success page revealing keys (copy buttons); order history; socket middleware that invalidates RTK Query tags on events and on every reconnect.
- **QA:**
  - Concurrent purchases of the last key never double-sell.
  - Failed payment rolls back and releases keys.
  - Out-of-stock at checkout shows a clean error.
  - Two browser contexts: a change in one updates the other without reload.
  - Reconnect triggers a refetch.
  - Full Playwright journey: search → product → cart → pay → key shown → visible in order history.
- **Done when:** a signed-in user can buy a game end to end, and see the key later in order history.

### Phase 7 — Styling pass, hardening, delivery (`feature/phase-7-polish-delivery`)

- **Frontend:** compare every page against eneba.com using Playwright screenshots; fix spacing, typography, hover/focus states and the mobile layout.
- **Backend:** validation sweep, DB index check, structured error responses, rate limits reviewed.
- **QA:** full regression run; basic accessibility checks (keyboard navigation, contrast, labels).
- **Agent deliverables:** README (what it is, architecture diagram, how to run locally, seeded test account, known limitations), complete `DECISIONS.md`, complete `ai-logs/` including `raw/` transcripts, a final secrets check, the phase handoff note.
- **Owner-only delivery checklist:**
  - Production check of the full user journey on the live URL.
  - Merge `development` → `main`, tag `v1.0`, point Heroku auto-deploy at `main`.
  - Make sure README notes that `main` holds the final release and work happened on `development` and phase branches.
  - Send the GitHub link, the public URL and the AI logs.
- **Done when:** all deliverables in §10 are ready and the owner can explain every part of the code.

## 9. Decisions to record in `DECISIONS.md` (starter list)

- Go instead of PHP; why REST instead of GraphQL.
- Standard Go project layout; `internal` only, no `pkg`.
- Modular monolith with independent homepage modules instead of real microservices.
- Single origin (Go serves the SPA) to avoid cross-site cookie and CORS problems.
- JWT (HS256) in an httpOnly cookie instead of server-side sessions or localStorage tokens; 24 h expiry, no refresh or revocation (and what the extension would be).
- RTK Query for server state; the socket sends invalidation events only.
- Simulated payments behind an interface.
- Heroku (paid) instead of a free-tier host: no cold starts; the same container also runs on free hosts. Note this against the assignment's "free-tier" wording.
- Seed/generated data and placeholder images instead of real catalog data.
- Git and GitHub handled manually by the owner; agents write handoff notes instead.
- Any scope that was cut and why.

## 10. Deliverables (no evaluation without these)

1. GitHub link(s) to the project.
2. Public URL of the deployed app.
3. Full agent chat history (prompts and responses) as markdown files in `ai-logs/` (plus the planning chat).

## 11. Risks and mitigations

- **Deployment surprises:** deploy from the first phase; `development` auto-deploys.
- **Go learning curve:** keep code simple; write tests; the owner reviews each phase before committing.
- **JWT mistakes:** pin the algorithm, enforce expiry, keep the secret in env only, and cover tampered/expired/`none` tokens with tests.
- **Heroku WebSocket idle timeout:** ping every ~25 s plus refetch on reconnect.
- **Agent logs incomplete:** logging rule in agent definitions, a hook, and the raw transcript export as backup.
- **Agents touching git:** explicit rule in each agent definition (and optionally a hook that blocks mutating git commands).
- **Eneba site unreachable by Playwright:** the owner provides screenshots and style notes manually.
- **Time pressure:** if scope must be cut, trim in this order: homepage extras (keep banners, best sellers, deals), genre filter, mobile polish, order detail page, then live cart sync (falls back to refetch on focus). Never cut: deployment, the checkout transaction, the logs.
