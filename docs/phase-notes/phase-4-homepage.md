# Phase 4: Homepage blocks: handoff note

Branch `feature/phase-4-homepage`. Written on 2026-12-12.

## Goal

The landing page is built from API data, and each block loads, fails and renders empty on its own.

## What changed

- **Backend** (`app/backend`): migration `0005` (`banners`, `sales`). The seed adds 12 more `eGift Cards` and 12 more `Gaming eCards` products, fake sales and four banners. New `internal/home` package with `GET /api/home/banners`, `/categories`, `/best-sellers`, `/popular` and `/genres`. New `internal/platform/media` package serves the embedded banner images at `/banners/*`; `MEDIA_BASE_URL` is put in front of the image paths. A missing image is now a 404.
- **Frontend** (`app/frontend`): the homepage has banners, a category slider, "Recommended for you", three more product rows and genre squares. Later owner requests reshaped the sliders, banners and genre squares (D90–D93).
- **Docs:** `api/openapi.yaml`, `dev.docs/api.md`, `dev.docs/`, `DECISIONS.md` (D81–D96), `status/`, `README.md`.

## Acceptance criteria

| Criterion | Status |
|---|---|
| The landing page is built from API data | Met. Only headings and icons are written in the frontend. |
| Each block loads, fails and renders empty on its own | Met. `HomePage.test.tsx` covers it (D87). |
| Best sellers are computed from sales, with a fallback | Met. T4.1. |
| Endpoint tests | Met. Handler tests (B4.4) and T4.1. |
| Deals and new releases blocks (optional in the plan) | Not built (D81). |
| Playwright: one block fails, the rest still renders | **Not run.** Playwright is omitted for this phase (D88). |
| CI pipeline | **Not met.** CI is still missing (D51). |

## Test results

- **T4.1** (`home_integration_test.go`, nine subtests): the owner reported that the QA tester finished and all tests passed. It was not rerun against a database while writing this note.
- **Backend,** rerun without `TEST_DATABASE_URL`: `gofmt`, `go vet`, `go build` and `go test -count=1 -p 1 ./...` pass. Database tests, T4.1 included, are skipped.
- **Frontend,** rerun: lint, typecheck, 122 tests and the build pass.
- **Browser:** the frontend agent checked 1280 and 390 px, mostly against fixture data. Not checked in Firefox or Safari.

## Changes from the plan

- Sliders are a scrolling row, not pages of 5 (D90).
- Below 1024 px the banners are four equal tiles (D91).
- Every banner links to the unfiltered Store (D92).
- Genre squares show counts and load the rest on demand (D93).
- Banner images are served by the backend, not by the frontend (D89).

## Open items

1. **Banner labels do not match their links.** For example, "Top Steam deals" opens the unfiltered Store (D92).
2. **"Show all" under the "Best selling" rows** sorts by popularity, not by sales (D90).
3. **The in-stock join has three copies** (`catalog`, `search`, `home`; D95). Change them together.
4. **Hardcoded purple** in `GenreSquares.tsx` (D93).
5. **Country-to-region map is duplicated** in the frontend (D66).
6. **Copied Eneba wording** (D65, D77). Revisit before any wider release.
7. **CI is still missing** (D51).
8. **Live check after deploy:** not done yet.

## To do on deploy

- Run `go run ./cmd/seed -reset` against Neon, from `app/backend`.
- Set `MEDIA_BASE_URL` to `https://eia-app-7c4d.onrender.com` for full image URLs. Unset keeps them relative, which also works.

## Suggested commit message

Part of the phase is already committed on this branch. This covers the remaining changes.

```
Phase 4: home integration tests and phase close

Add integration tests for the five home endpoints (T4.1), mark the
endpoints built, record D90-D96, and add the Phase 4 handoff note.

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Draft PR description

**Phase 4: Homepage blocks** (`feature/phase-4-homepage` into `development`)

Builds the landing page from five `/api/home/*` endpoints: banners, categories, best sellers, popular products and genres. Each block loads, fails and renders empty on its own. Banner images are embedded in the backend.

Not done: CI (D51). Playwright is omitted for this phase (D88). Banners link to the unfiltered Store (D92). See `DECISIONS.md` D81–D96 and `docs/phase-notes/phase-4-homepage.md`.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
