# Phase 3: Search: handoff note

Branch `feature/phase-3-search`. Written by the team-lead on 2026-12-12.

## Goal

A typo in the header search still finds the right product.

## What changed

- **Backend** (`app/backend`): migration `0004` (GIN trigram index on `products.name`). `GET /api/products` and `GET /api/filters` take an optional `q`, with the matching rule of D69. With `q` and no `sort`, results are in relevance order. Filter counts and the price range cover only the matching products. `GET /api/search/suggest` returns up to 5 products. The full list endpoint `GET /api/search` was removed (D74). Shared helpers moved to `internal/platform/httpx` (B3.3).
- **Frontend** (`app/frontend`): a search field in the header on every page except checkout (`/checkout` is not built yet). The header search, recent searches and Enter go to `/store?q=<text>`. The Store shows the text as a removable chip, with the other filter chips. The header dropdown shows suggestions with keyboard navigation. Eneba-style restyle (owner request, D76). The product card, grid and pagination live in `src/shared/`.
- **Docs:** `api/openapi.yaml` and `dev.docs/api.md` (`/api/search` removed; `q` added to products and filters; suggest verified), `dev.docs/`, `DECISIONS.md` (D68–D80), `status/`, `README.md`.

## Acceptance criteria

| Criterion | Status |
|---|---|
| A typo in the header search still finds the right product | Met. T3.1 finds "The Witcher 3" for `wtcher`. Checked by hand against the dev server: `wtcher` finds the two Witcher 3 products. |
| Partial names are found | Met. T3.1 (`witch`). |
| Empty results are handled | Met. T3.1 (`zzqx` gives an empty list). The UI shows the no-match message (D77). |
| Offer scope (in-stock offers only) | Met. T3.1. |
| Suggest limits | Met. T3.1: at most 5 results, and an empty list under 2 characters. |
| Playwright: type, pick a suggestion, land on the product | **Not run.** Playwright is omitted for this phase (D73). |
| CI pipeline | **Not met.** CI is still missing (D51). |

## Test results

As reported by the agents; the team-lead did not rerun them.

- Backend: `gofmt`, `go vet`, `go build` and `go test -count=1 -p 1 ./...` pass against the dev Postgres. T3.1: 6 of 6 subtests pass. T2.1 still 4 of 4. No product bugs found.
- Test harness (D80): `testPool` now sets `search_path` to `catalog_test,public`, so the migration and queries find `pg_trgm` in `public`. Test code only, with the owner's permission.
- Frontend: lint, typecheck, 97 tests and the build pass, as reported by the frontend agent. Checked by hand on a dev server against the backend at 1280 and 390 px.

## Changes from the plan

- Search lives on the Store page, not on a `/search` page. The separate result list endpoint is gone (D74, D75). Supersedes D70 and D71.
- Search matching is shared by the product list and the filters (D75).
- The Eneba-style search and the no-match message follow the owner's requests (D76, D77).
- The Store has no search box of its own; name search is in the header (D70, as kept by D74).

## Open items

1. **Copied Eneba wording** in the no-match message (D77) and the product page's info rows (D65). Owner accepted the demo risk; revisit before any wider release.
2. **Duplicated in-stock join** in `catalog` and `search` (D78). Change both together.
3. **Country-to-region map is duplicated** in the frontend (D66).
4. **CI is still missing** (D51).
5. **Live check after deploy.** Search for a typo on the live site (for example `wtcher`).

## Environment variables

None new. The integration tests use the existing `TEST_DATABASE_URL`.

## Suggested commit message

```
Phase 3: search

Add a trigram index and a text match (name prefix or word similarity)
to the Store: GET /api/products and GET /api/filters take q, results
are in relevance order without a sort, and GET /api/search/suggest
feeds the header dropdown. Search lives on the Store page (/store?q=);
the separate search list endpoint and page were removed. Add the
Eneba-style search, record D68-D80, and the Phase 3 handoff note.
T3.1 integration tests pass.

Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>
```

## Draft PR description

**Phase 3: Search** (`feature/phase-3-search` into `development`)

Adds search to the Store. The header search opens `/store?q=<text>`, where the text matches product names by prefix or by similarity to a word, so typos still find the product. The header dropdown shows up to 5 suggestions with keyboard navigation. Filter counts and the price range follow the text.

Not done: CI (D51). Playwright is omitted for this phase (D73). Copied Eneba wording in the no-match message and the product page info rows is accepted for the demo (D65, D77). See `DECISIONS.md` D68–D80 and `docs/phase-notes/phase-3-search.md`.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
