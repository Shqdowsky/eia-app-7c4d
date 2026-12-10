# Frontend status

Written by the frontend-developer. Add one row per task from `dev.docs/task-frontend.md` when you start it, and update the row when you finish or get blocked.

Status values: `in progress`, `done`, `blocked`. Date format `YYYY-MM-DD`.

| Task | Status | What was done | Date | Notes |
|---|---|---|---|---|
| F0.1 | done | Vite + React + strict TS app `eia-app-frontend`, Tailwind v4, ESLint, Vitest with RTL and jsdom, `.editorconfig`, dev proxy, `@shared` alias. | 2026-12-10 | lint, typecheck, 8 tests, build pass; `npm run dev` serves 200. Pinned react-router 7 (8 needs Node 22.22), jsdom 29 (31 needs 22.22) and TypeScript 6 (typescript-eslint does not support 7). Local Node is 22.18. |
| F0.2 | done | `app/shared/styles/tokens.css` (Tailwind `@theme`) and `docs/design-notes.md`, from eneba.com home, store and product pages at 1440 and 390 px. | 2026-12-10 | No bot check. For DECISIONS.md: the Tailwind spacing step is 5 px, not 4 px, to match Eneba; Metropolis is named in the font stack but not downloaded. `fg-muted` on `surface` is only 3.7:1. |
| F0.3 | done | Router, `Layout`, `Header`, `Footer`, home placeholder, 404, skip link, focus styles. | 2026-12-10 | Component tests pass. Checked in the browser at 1440 and 390 px. |
| F0.4 | done | Store, RTK Query `getHealth`, `HealthStatus`, `src/shared.ts`. Code and tests are complete (ok, 503, network error, loading). | 2026-12-10 | Verified against the running backend: footer shows "API: ok". Question for team-lead: `.env.example` (B0.6) is not in the backend commit or on disk. Docker image not built; a root `.dockerignore` is still advisable. Tests shim `Request` because Node rejects relative URLs. |
| Owner request | done | Replaced the placeholder name `eia-app-7c4d` with the Eneba name, logo, favicon and touch icon; footer says it is a demo and not the real Eneba. | 2026-12-10 | Overrides "no Eneba logos or images" (plan section 1, D22, F0 rules): team-lead to update those and the `openapi.yaml` title. |
| Owner request | done | Added the Metropolis font (`@fontsource/metropolis`, weights 400, 600, 700, 800), bundled with the app. | 2026-12-10 | New dependency, public domain. Replaces the "do not download fonts" part of F0.2. |
| Owner request | done | 404 page now matches Eneba's: same text, button, ghost artwork and background. | 2026-12-10 | Copies Eneba text and images, which the plan and D22 forbid: team-lead to update. |

Notes column: test results (lint, typecheck, tests, build), shortcuts for `DECISIONS.md`, blockers, questions for the team-lead.
