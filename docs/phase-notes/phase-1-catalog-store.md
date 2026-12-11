# Phase 1: Catalog and Store: handoff note

Branch `feature/phase-1-catalog-store`. Written by the team-lead on 2026-12-11.

## Goal

The whole seeded catalog can be browsed and filtered on the live site, with the filters, sort and page kept in the URL.

## What changed

- **Backend** (`app/backend`): tables for products, sellers and offers (`0002`) and the owner's extra filters (`0003`). Seed command `cmd/seed` (174 products, 690 offers, deterministic, `-reset`). `GET /api/products` and `GET /api/filters`. `/healthz` ping timeout raised from 2 s to 5 s.
- **Frontend** (`app/frontend`): `/store` page with a filter sidebar (six groups, price range), sort, product grid with placeholder covers and loading, error and empty states, and pagination. Filter state lives in the URL. Categories menu in the header.
- **Docs:** `api/openapi.yaml` and `dev.docs/api.md` (both endpoints `built`), `dev.docs/`, `DECISIONS.md` (D36–D55), `status/`, `README.md`, `docs/eneba-categories.md` (the category tree the menu uses).

Owner requests during the phase: the three extra filters (B1.7), the country dropdown, the Eneba-style sidebar, and the categories menu (D47, D52–D54).

## Acceptance criteria

| Criterion | Status |
|---|---|
| `GET /api/products`: filters, sort, pagination, 400 on bad input | Met. Built and checked by the backend agent; checked by hand by the owner. |
| `GET /api/filters`: values with counts and price range | Met. |
| Store page: sidebar, sort, grid, pagination | Met. Checked by hand by the owner (D51). |
| Filter state in the URL, Back works | Met. Reported by the frontend agent. |
| Header link to `/store` (F1.1) | **Not met as written.** The header has no direct "Store" link. Store is reached through the categories menu and the home page's "Browse the store" link. See open items. |
| Seeded catalog is browsable on the live site | Not yet checked on the live site. The seed has not been run on Neon. |
| CI pipeline (T1.1) and integration and Playwright tests (T1.2, T1.3) | **Not met.** Skipped by the owner (D51). |
| `/healthz` ping timeout raised to 5 s (B1.6) | Met. |

## Test results

As reported by the agents; the team-lead did not run anything.

- Backend: `gofmt`, `go vet`, `go build ./...` and `go test -count=1 ./...` pass. The catalog and database tests run only with `TEST_DATABASE_URL` set.
- Frontend: lint, typecheck, 50 tests and the build pass. Checked in a browser at 390, 1024 and 1440 px, and against the running backend.
- QA: skipped (D51).

## Changes from the plan

- Country is a dropdown without counts, not a checkbox list (D52).
- Sidebar groups are in Eneba's order, and groups collapse with an arrow and a count badge (D53).
- Categories menu added to the header (D54).
- A reversed price range is swapped, not reset (D55).
- Count and page are two queries without a shared transaction (D50).

## Open items

1. **Header "Store" link (F1.1).** Add a direct link to `/store` in the header, next to the categories button. This is a small frontend change. Owner to decide.
2. **`docs/eneba-categories.md` is untracked.** The menu and its test read it, so commit it with the code.
3. **`docs/design-notes.md` was edited** by the frontend agent, outside its area, to describe the new sidebar. Owner to confirm the change, or revert it.
4. **Stale comment in `menu.ts`.** It says `menu.test.ts` compares the tree with the doc. The test is `CategoriesMenu.test.tsx`. Frontend agent to fix the comment.
5. **Phase 0 items still open:**
   - CI (T1.1) is missing (D30, D51).
   - Contrast: `fg-muted` on `surface` is 3.7:1 (D35). The categories menu's greyed text is `fg-muted` on `page`, at 4.79:1.
   - Neon's direct connection string: the seed needs it (D25). Owner to confirm the `DATABASE_URL` in `.env` is the direct one.
6. **Seed on Neon.** Run `go run ./cmd/seed -reset` once in `app/backend` against the Neon database before the live check.
7. **Stale Heroku mentions** in `PROJECT_PLAN.md`, the Dockerfile comment and `ai-logs/README.md` (carried from Phase 0).

## Environment variables

No new variables. The seed and the server use the existing `DATABASE_URL`. Phase 5 will add `JWT_SECRET`.

## Suggested commit message

```
Phase 1: catalog and store

Add catalog tables, a seed command with 174 products, GET /api/products
and GET /api/filters, and the Store page with filters, sort, pagination
and URL state. Add the categories menu, the country dropdown and the
Eneba-style sidebar. Record D36-D55 and the Phase 1 handoff note.

QA skipped by the owner (D51).
```

## Draft PR description

**Phase 1: Catalog and Store** (`feature/phase-1-catalog-store` into `development`)

Adds the product catalog and the Store page. The API lists products with six filter groups, price range, four sorts and pagination, and lists the filter values with counts. The Store keeps every filter, the sort and the page in the URL. The header has a categories menu with Eneba's category tree.

Live: https://eia-app-7c4d.onrender.com/ (after the seed runs on Neon).

Not done: QA (T1.1–T1.3), skipped by the owner, who checked the phase by hand. The header has no direct "Store" link yet. See `DECISIONS.md` D36–D55 and `docs/phase-notes/phase-1-catalog-store.md`.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
