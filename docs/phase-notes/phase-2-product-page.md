# Phase 2: Product page: handoff note

Branch `feature/phase-2-product-page`. Written by the team-lead on 2026-12-11.

## Goal

Any product opens from the Store, and sellers can be compared.

## What changed

- **Backend** (`app/backend`): `GET /api/products/{slug}`. Returns the product, its type and operating systems, and its offers. Only active offers with stock above 0 are listed, cheapest first. An unknown slug gives 404 `not_found`. A product with no such offer still opens, with `offers: []` and a null price (D57). Handler tests (B2.2) and three database checks (T2.1) are in place.
- **Frontend** (`app/frontend`): route `/products/:slug`. Store cards are whole-card links. The product page has a three-column hero (cover, details, price card), then the offers: "Recommended offers" (the two best-rated sellers) and "Other offers" (the rest, in price order). "Buy now" and "Add to cart" are disabled until Phase 6. Loading, not-found and error states. The placeholder cover and the price formatter moved to `src/shared/`.
- **Docs:** `api/openapi.yaml` (`getProduct`), `dev.docs/api.md` (endpoint `verified`), `DECISIONS.md` (D56–D67), `dev.docs/`, `status/`, `README.md`.

## Acceptance criteria

| Criterion | Status |
|---|---|
| Any product opens from the Store | Met in tests and in a browser against routed fixtures (frontend). Not checked on the live site: the owner checks after the deploy. |
| Sellers can be compared | Met. Offers show seller, rating, price and stock. |
| Unknown product gives 404 | Met. T2.1 passes. |
| Offer ordering | Met. T2.1 passes (500, 700, 900). |
| Out-of-stock rendering | Changed by decision (D57): out-of-stock offers are hidden, not shown as "sold out". T2.1 checks they are left out. |
| Migrations | None needed (D61). |
| CI pipeline | **Not met.** CI is still missing (D51). |

## Test results

As reported by the agents; the team-lead did not rerun them.

- Backend: `gofmt`, `go vet` and `go build` pass. `go test -count=1 -p 1 ./...` passes against the dev Postgres. T2.1: 4 of 4 subtests pass. No bugs found.
- Frontend: lint, typecheck, 74 tests and the build pass. Checked in a browser at 1280 and 390 px with routed fixtures. The real backend was not reachable from the agent's environment, so the live API was not checked from the frontend side.
- QA: T2.1 done (qa-tester, 2026-12-11). Playwright was not run for this phase.

## Changes from the plan

- The page is at `/products/:slug` (D56).
- Out-of-stock offers are hidden, not shown as sold out (D57).
- "Buy now" and "Add to cart" are disabled until Phase 6 (D58, D64).
- Offers are split into "Recommended" and "Other" (D63), and the hero follows the reference layout (D67).
- Product type and operating systems are shown (D61).
- The header has no Store link; the Store is reached through Categories > All offers (D60).

## Open items

1. **"Instant refunds" and "Digital key" text (D65). Resolved.** The owner keeps them to simulate the real Eneba product page for the demo. This goes against the plan's rule on not copying Eneba text, so revisit it before any wider release.
2. **Country-to-region map is duplicated** in the frontend (`features/product/countryFitsRegion.ts`, D66). Upgrade: return each country's region from `/api/filters`.
3. **CI is still missing** (D51). The owner sets the required checks once CI exists.
4. **Contrast** (D35, carried from Phase 0): `fg-muted` on `surface` is 3.7:1. Phase 7.
5. **Live check after deploy.** Open a product from the Store on the live site, and check that the API returns the offers.

## Environment variables

None new.

## Suggested commit message

```
Phase 2: product page with offers

Add GET /api/products/{slug} (active, in-stock offers only, 404 for an
unknown slug), the product page at /products/:slug, whole-card links
from the Store, and the offers list with recommended and other offers.
Record D56-D67 and the Phase 2 handoff note. T2.1 integration tests pass.

Co-Authored-By: Claude Haiku 5.5 <noreply@anthropic.com>
```

## Draft PR description

**Phase 2: Product page with offers** (`feature/phase-2-product-page` into `development`)

Any product opens from the Store. The product page shows the cover, details, type and operating systems, and the offers, split into recommended and other sellers. The API returns only active offers in stock, cheapest first, and 404 for an unknown slug.

Known risk: the "Digital key" and "Instant refunds" rows copy Eneba's product page wording for the demo, kept by the owner's decision (D65). CI is still missing (D51). See `DECISIONS.md` D56–D67 and `docs/phase-notes/phase-2-product-page.md`.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
