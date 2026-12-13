# Phase 5: Authentication: handoff note

Branch `feature/phase-5-auth`. Written on 2026-12-12.

## Goal

People can create an account, sign in and sign out, and `/checkout` and `/orders` are closed to signed-out visitors.

## What changed

- **Backend** (`app/backend`): migration `0006` (`users`); new `internal/auth` package with `POST /api/auth/register`, `/login`, `/logout` and `GET /api/me`; bcrypt passwords; a 24 h HS256 JWT in the `eia_session` cookie; `Origin`, content type and body size checks; a limit of 10 attempts per minute per IP. `JWT_SECRET` is now required.
- **Frontend** (`app/frontend`): `/login` and `/register` in Eneba's layout, the header account area, a route guard, and "Coming soon" pages at `/checkout` and `/orders`.
- **Docs:** `api/openapi.yaml` (auth endpoints; unquoted values that made it invalid YAML are fixed), `dev.docs/`, `DECISIONS.md` (D97–D108), `status/`, `README.md`.

## Acceptance criteria

| Criterion | Status |
|---|---|
| `/checkout` and `/orders` are inaccessible while signed out | Met. The frontend route guard redirects to `/login` and returns afterwards. |
| Duplicate email, wrong password | Met. T5.1. |
| Missing cookie, expired token, tampered signature, `alg: none` give 401 | Met. T5.1. |
| Rate limiting on register and login | Met locally. **Probably bypassable in production** (D106). |
| `/ws` uses the same token check | Moved to Phase 6 (D102). |
| Playwright: register, log in, protected redirect, log out | **Not run.** Playwright is omitted for this phase (D103). |
| CI pipeline | **Not met.** CI is still missing (D51). |

## Test results

- **T5.1** (`auth_integration_test.go`): the QA tester reports 3 of 3 tests passing on a temporary local PostgreSQL. No bugs found.
- **Backend,** rerun without `TEST_DATABASE_URL`: `gofmt`, `go vet` and `go test -count=1 -p 1 ./...` pass. Database tests are skipped.
- **Frontend,** rerun: lint, typecheck, 148 tests and the build pass. Some earlier runs had 5 s timeouts on a busy machine.
- **Browser:** the frontend agent checked register, log in, log out, wrong password and the return path against the running backend at 1280 and 390 px. Not checked in Firefox, Safari or with a screen reader.

## Changes from the plan

- `Secure` is set on the cookie in production only (D99).
- The greeting and the signed-out header follow Eneba, at the owner's request (D104, D105).

## Open items

1. **Attempt limit and `X-Forwarded-For`** (D106). Verify on the live site and fix if confirmed.
2. **A signed-out token stays valid until it expires** (D7).
3. **Copied Eneba wording:** now also on the sign-in pages (D104). Revisit before any wider release.
4. **CI is still missing** (D51).
5. **Test user in the dev database:** delete the leftover `f5-check-…@example.com` account.
6. **Live check after deploy:** not done yet.

## To do on deploy

- Set `JWT_SECRET` (at least 32 random bytes) on Render **before** deploying, or the server will not start.
- The migration runs at server start.

## Suggested commit message

Part of the phase is already committed on this branch. This covers the remaining changes.

```
Phase 5: auth integration tests and phase close

Add integration tests for register, login, logout and bad tokens
(T5.1), mark the auth endpoints built, record D104-D108, and add the
Phase 5 handoff note.

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Draft PR description

**Phase 5: Authentication** (`feature/phase-5-auth` into `development`)

Adds accounts: register, log in and log out with a JWT in an httpOnly cookie, sign-in pages in Eneba's layout, and protected `/checkout` and `/orders` placeholders.

Needs `JWT_SECRET` on the host before deploy. Known risk: the attempt limit reads the first `X-Forwarded-For` entry and can probably be bypassed (D106). Not done: CI (D51). Playwright is omitted (D103). See `DECISIONS.md` D97–D108 and `docs/phase-notes/phase-5-auth.md`.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
