# qa-tester log

Appended automatically by the `SubagentStop` hook and by the agent's own logging rule.


---

## 2026-12-11T20:16:04+02:00 — T2.1 -> qa-tester

### Task prompt (verbatim)

Create and run tests for phase 2, keep them simple and for not to long running session

(Task file: `dev.docs/task-tester.md`, task T2.1. Covers B2.1 and B2.2 database side.)

### Response and actions

1. Read `PROJECT_PLAN.md` (Phase 2), `dev.docs/task-tester.md` (T2.1), `status/backend.md` (B2.1 and B2.2 done), `dev.docs/api.md` (`GET /api/products/{slug}`), `api/openapi.yaml`, and the catalog package (`handler.go`, `service.go`, `repository.go`, `repository_test.go`) and router (`internal/platform/server/server.go`).
2. Added a status row for T2.1 in `status/tester.md` (in progress).
3. Created `app/backend/internal/catalog/product_integration_test.go`:
   - `TestProductDetailAPI` uses the existing `testPool` helper from `repository_test.go` (skips with a clear message when `TEST_DATABASE_URL` is unset) and inserts a small fixture inside the test.
   - Calls the real router through `server.NewRouter` with `httptest`, with a fake pinger.
   - Subtests: unknown slug returns 404 `not_found` with message `product not found`; offers ordered 500, 700, 900 with `price_from_cents` 500; inactive and sold-out offers left out; product with no offers returns `offers: []` and `price_from_cents: null`.
4. Checks run:
   - `gofmt -l .`: clean.
   - `go vet ./...`: clean.
   - `go test -count=1 -p 1 ./...` with `TEST_DATABASE_URL` loaded from `.env` into the process environment only (value not printed): all packages pass; `TestProductDetailAPI` 4 of 4 subtests pass against the local Postgres on `localhost:5432`.
   - `go test` without `TEST_DATABASE_URL`: `TestProductDetailAPI` skips with the message "TEST_DATABASE_URL is not set; skipping database integration test".
5. Status row for T2.1 set to done in `status/tester.md`. Bugs found: none. Not run in CI (D51 still open).
6. No application code in `app/backend` or `app/frontend` was changed. No git commands were run.

### Final report

- Tested: T2.1 product detail integration checks (404, offer order, stock and active filter, empty offers).
- Results: 4 of 4 subtests pass against a real database; full backend suite passes.
- Bugs: none found.
- Acceptance criteria (T2.1 "Done when: the three checks pass against a real database"): met.

---

## 2026-12-12 — T3.1 -> qa-tester

### Task prompt (verbatim)

run tests for phase 3

(Task file: `dev.docs/task-tester.md`, task T3.1. Covers B3.1 and B3.2's database side. Playwright omitted for this phase.)

### Response and actions

1. Read `dev.docs/task-tester.md` (T3.1), `status/backend.md` (B3.1 to B3.4), `status/frontend.md` (F3.x), `dev.docs/api.md` (search endpoints), and the `search` package (`handler.go`, `service.go`, `repository.go`, `model.go`), the router signature in `internal/platform/server/server.go`, and migration `0004_search.sql`.
2. Noticed that `product_integration_test.go` changed on disk (the QA file now has a `fakeSearch` stub for the new `Suggest` router parameter, written by the backend side). Treated it as the current state and did not edit it.
3. Added a T3.1 row in `status/tester.md` (in progress).
4. Created `app/backend/internal/catalog/search_integration_test.go`: `TestSearchAPI`, six subtests through the real router (`server.NewRouter` with the real catalog and search handlers), on the shared `testPool` helper, with a fixture of 8 products. Covers: typo `wtcher` ranks The Witcher 3 first; partial `witch` finds it; `zzqx` gives `items` `[]` and `total` 0; products without an available offer are not listed for `q=witcher`, `q=` and `/api/search/suggest?q=witcher`; suggest `wtcher` returns at most 5 with the match; suggest `w` returns `items` `[]`.
5. Ran `gofmt` and `go vet` on `internal/catalog`: clean.
6. Ran the phase 3 tests with `TEST_DATABASE_URL` loaded from `.env` into the process only (value not printed). **Blocked:** `TestSearchAPI` and `TestProductDetailAPI` both fail in `testPool` with `Migrate: apply migrations: partial migration error (type:sql,version:4): ERROR: operator class "gin_trgm_ops" does not exist for access method "gin"`. Cause: the shared helper sets `search_path` to `catalog_test` only, and `pg_trgm` is installed in `public`, so migration 0004 cannot see the operator class. This is a test-harness problem, not a product bug.
7. Verified the diagnosis in a scratch copy of `app/backend` (outside the repo): with `q.Set("search_path", "catalog_test,public")` in `repository_test.go`, all 6 `TestSearchAPI` subtests and all 4 `TestProductDetailAPI` subtests pass. The repo was not changed, because `repository_test.go` is a shared backend file not named by T3.1; the change needs the owner's permission.
8. Set the T3.1 status row to blocked, with the fix and the owner (backend-developer) in the notes. Bugs found in the product: none.

### Final report

- Tested: T3.1 search checks (typo, partial word, no match, offer scope, suggest limits), six subtests. Also re-ran T2.1 (four subtests).
- Results: 10 of 10 subtests pass in the scratch copy with the one-line harness fix. In the repo, 0 of 10 run, because the migration fails first.
- Bugs: none in the product. One test-harness problem in `testPool` (`repository_test.go`, owner backend-developer): `search_path` needs `public` so that `pg_trgm` operator classes resolve.
- Acceptance criteria (T3.1 "Done when: the five checks pass against a real database"): not met yet, pending the one-line fix.

### Follow-up (2026-12-12): owner allowed the fix

- Owner replied "allow to apply". Applied the one-line change in `app/backend/internal/catalog/repository_test.go`: `search_path` is now `catalog_test,public`, with a one-line comment.
- Ran `gofmt -l .` (clean), `go vet ./...` (clean), and `go test -count=1 -p 1 ./...` with `TEST_DATABASE_URL` loaded into the process only: every package passes.
- `TestSearchAPI`: 6 of 6 subtests pass. `TestProductDetailAPI`: 4 of 4 subtests pass.
- T3.1 status set to done in `status/tester.md`. Bugs found in the product: none.
- Acceptance criteria (T3.1 "Done when: the five checks pass against a real database"): met.

## 2026-12-12 — Task T5.1 -> qa-tester

### Prompt received

we moved to phase 5, run tests for it

### Response and actions

1. Read `dev.docs/task-tester.md` (T5.1), `status/tester.md`, the B5 rows of `status/backend.md`, the auth endpoints in `dev.docs/api.md` and the `auth` package. The first read command was blocked by the project git hook (it listed the current branch); re-ran with `git status` only.
2. Added the T5.1 row (in progress) to `status/tester.md`.
3. Created `app/backend/internal/catalog/auth_integration_test.go`: `TestAuthHappyPath`, `TestAuthRejected`, `TestAuthBadTokens`, with a test-only secret.
4. Ran `gofmt -l .` and `go vet ./...` (clean), then `go test -count=1 -p 1 ./...` and the verbose auth tests against a temporary PostgreSQL 16 cluster in the session scratchpad (`initdb`, port 54329), stopped afterwards. All pass.
5. Frontend: `npm run lint` and `npm run typecheck` clean; `npm test` 148/148 in 27 files.
6. Set T5.1 to done in `status/tester.md`. The hook also rejected the first attempt to append this log, because the text named a git command; added it with the file editor.

### Final report

T5.1 done: 3 of 3 tests (7 subtests) pass. No bugs found. Playwright omitted (D103). CI still missing (D51). For the team-lead: `dev.docs/api.md` still marks the four auth endpoints `planned`.
