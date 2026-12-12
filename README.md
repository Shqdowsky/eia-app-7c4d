# eia-app-7c4d: Phase 4, Homepage blocks

Branch `feature/phase-4-homepage`. A game-key marketplace in Eneba's style (Go API, React app, PostgreSQL). Live: https://eia-app-7c4d.onrender.com/

Phase 4 builds the landing page from API data. Phase 3 (search) is closed: [docs/phase-notes/phase-3-search.md](docs/phase-notes/phase-3-search.md).

**Goal:** the landing page is built entirely from API data, and each block loads, fails and renders empty on its own.

**Status:** closed, see [docs/phase-notes/phase-4-homepage.md](docs/phase-notes/phase-4-homepage.md). Playwright is omitted for this phase (D88), and CI is still missing (D51). The live site is not checked yet.

## Sign-in secret

The server does not start without `JWT_SECRET` (at least 32 bytes), which signs the sign-in cookie. Generate one with:

```
openssl rand -base64 48
```

Put it in `.env` as `JWT_SECRET=...` for local development, and set it in the environment of the live site. Never commit it.

## What was built

The homepage, top to bottom (D81):

1. **Banners:** four, one open at a time on desktop and four equal tiles below 1024 px; all link to the Store (D91, D92).
2. **Category slider:** 8 product types and 6 platforms, each linking to the Store with that one filter (D84).
3. **Recommended for you:** the 5 products with the most sales (D82).
4. **Top games by popularity:** a scrolling row of 15 games (D90).
5. **Best selling eGift Cards** and 6. **Best selling gift cards:** two more rows (D85).
7. **Genre squares:** purple squares with a count, an icon and the genre name, each linking to the Store with that genre; 7 first, then "Load more" (D86, D93).

Each block has its own endpoint (`/api/home/...`, see [dev.docs/api.md](dev.docs/api.md)), so one failing block does not break the others (D87). New data: a `banners` table, a `sales` table with seeded fake sales, and 12 more products of each gift card type.

## Tasks

Task details are in `dev.docs/`. Results are reported in `status/`.

### Backend ([task-backend.md](dev.docs/task-backend.md))

| Task | What | Status |
|---|---|---|
| B4.1 | Migration `0005`: `banners` and `sales` | done |
| B4.2 | Seed: 12 more gift cards of each type, sales, four banners | done |
| B4.3 | `internal/home`: banners, categories, best sellers, popular, genres | done |
| B4.4 | Handler tests | done |

### Frontend ([task-frontend.md](dev.docs/task-frontend.md))

| Task | What | Status |
|---|---|---|
| F4.1 | Endpoints and types | done |
| F4.2 | Banner strip | done |
| F4.3 | Category slider | done |
| F4.4 | Product blocks: recommended and three sliders | done |
| F4.5 | Genre squares | done |
| F4.6 | Page composition and independence | done |

### Tester ([task-tester.md](dev.docs/task-tester.md))

| Task | What | Status |
|---|---|---|
| T4.1 | Five integration tests, one per home endpoint | done |
