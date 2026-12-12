# Tester status

Written by the qa-tester. Add one row per task from `dev.docs/task-tester.md` when you start it, and update the row when you finish or get blocked.

Status values: `in progress`, `done`, `blocked`. Date format `YYYY-MM-DD`.

| Task | Status | What was done | Date | Notes |
|---|---|---|---|---|
| T5.1 | done | Auth integration tests (happy path, rejected sign-up and logins, bad tokens) in `app/backend/internal/catalog/auth_integration_test.go`, through the real router with the real auth handler. | 2026-12-12 | 3 of 3 tests (7 subtests) pass against a temporary local PostgreSQL 16 cluster (not the dev database), stopped afterwards. Full backend `go test -count=1 -p 1 ./...` passes; `gofmt` and `go vet` clean. Frontend lint and typecheck clean, 148 of 148 unit tests pass. Playwright omitted (D103). Not run in CI (D51). Bugs found: none. |
| T4.1 | done | Home endpoint integration tests (banners, best sellers, popular, categories, genres; nine subtests) in `app/backend/internal/catalog/home_integration_test.go`, through the real router. | 2026-12-12 | All tests pass, as reported by the owner; row added at phase close. Not CI-run (D51). |
| T3.1 | done | Search integration tests (typo, partial word, no match, offer scope, suggest limits) in `app/backend/internal/catalog/search_integration_test.go`, through the real router. Five checks, six subtests. | 2026-12-12 | Pass 6 of 6 against the dev Postgres (`TEST_DATABASE_URL` loaded into the process only). Full backend `go test -count=1 -p 1 ./...` passes; `gofmt` and `go vet` clean. Fixed a test-harness bug with owner permission: `testPool` in `app/backend/internal/catalog/repository_test.go` now sets `search_path` to `catalog_test,public`, because migration `0004_search.sql` needs the `pg_trgm` operator class in `public`. This also unblocked T2.1 (still 4 of 4). No product bugs found. Not run in CI (D51). |
| T2.1 | done | Product detail integration tests in `app/backend/internal/catalog/product_integration_test.go`: unknown slug 404 (`not_found`), offer order (500, 700, 900; `price_from_cents` 500), inactive and sold-out offers left out, and a product with no offers gives `offers: []` and `price_from_cents: null`. Runs through the real router (`server.NewRouter`) on the shared `testPool` helper. | 2026-12-11 | Ran against the dev Postgres from `.env` (`TEST_DATABASE_URL` loaded into the process only): 4 of 4 subtests pass (1 top-level test). Full backend `go test -count=1 -p 1 ./...` passes; `gofmt -l` clean; `go vet` clean. Without `TEST_DATABASE_URL` the test skips with a clear message. Bugs found: none. Not CI-run (D51). |

Notes column: pass/fail counts, bugs found (with the owning agent and the task ID, for example `bug in B1.2`), blockers.
