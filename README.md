# eia-app-7c4d: Phase 5, Authentication

Branch `feature/phase-5-auth`. A game-key marketplace in Eneba's style (Go API, React app, PostgreSQL). Live: https://eia-app-7c4d.onrender.com/

Phase 5 adds accounts. Phase 4 (homepage) is closed: [docs/phase-notes/phase-4-homepage.md](docs/phase-notes/phase-4-homepage.md).

**Goal:** people can register, log in and log out, and `/checkout` and `/orders` are closed to signed-out visitors.

**Status:** closed, see [docs/phase-notes/phase-5-auth.md](docs/phase-notes/phase-5-auth.md). Playwright is omitted for this phase (D103), and CI is still missing (D51). The live site is not checked yet, and the attempt limit has a known risk there (D106).

## Sign-in secret

The server does not start without `JWT_SECRET` (at least 32 bytes), which signs the sign-in cookie. Generate one with:

```
openssl rand -base64 48
```

Put it in `.env` as `JWT_SECRET=...` for local development, and set it in the environment of the live site. Never commit it.

## What was built

- **Accounts:** email and password (bcrypt). Registering signs you in (D97, D100).
- **Sign-in:** a 24-hour signed token in an httpOnly cookie that JavaScript cannot read (D7, D99).
- **Protection:** an `Origin` check and 10 attempts per minute per IP (D99, D101).
- **Pages:** `/login` and `/register` in Eneba's layout, the header account area, and "Coming soon" pages at `/checkout` and `/orders` (D102, D104, D105).

The endpoints are in [dev.docs/api.md](dev.docs/api.md).

## Tasks

Task details are in `dev.docs/`. Results are reported in `status/`.

### Backend ([task-backend.md](dev.docs/task-backend.md))

| Task | What | Status |
|---|---|---|
| B5.1 | Migration `0006`: `users`, and `JWT_SECRET` | done |
| B5.2 | `internal/auth`: register, login, logout, me | done |
| B5.3 | Sign-in middleware, `Origin` check, rate limit | done |
| B5.4 | Unit tests and documentation | done |

### Frontend ([task-frontend.md](dev.docs/task-frontend.md))

| Task | What | Status |
|---|---|---|
| F5.1 | Endpoints and auth state | done |
| F5.2 | Log in and register pages | done |
| F5.3 | Header account | done |
| F5.4 | Protected pages | done |

### Tester ([task-tester.md](dev.docs/task-tester.md))

| Task | What | Status |
|---|---|---|
| T5.1 | Three auth integration tests | done |
