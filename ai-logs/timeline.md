# Timeline

One line per task. Label tasks `Task #N -> agent` so they match the logs.

| Time | Task | Agent | Description | Outcome |
|---|---|---|---|---|
| 2026-12-09 | Task #0 | team-lead | Agent setup, logging, skills, Phase 0 discussion and briefs (`api/openapi.yaml`, `dev.docs/*`, `DECISIONS.md`) | done |
| 2026-12-09 | Task #1 | backend-developer | Phase 0 backend, B0.1–B0.6 | done (`.env.example` not committed, D33) |
| 2026-12-10 | Task #2 | frontend-developer | Phase 0 frontend, F0.1–F0.4, plus three owner requests (Eneba branding, Metropolis font, 404 page) | done |
| 2026-12-10 | Task #3 | team-lead | Phase 0 review, live-site check, `DECISIONS.md` D25–D35, handoff note | done |
| 2026-12-10 | Task #4 | team-lead | Phase 1 discussion, contract, `dev.docs/*`, `DECISIONS.md` D36–D46, README | done |
| 2026-12-10 | Task #5 | backend-developer | Phase 1 backend, B1.1–B1.6, plus owner request B1.7 (`country`, `product_type`, `os` filters, 30 non-game products) | done |
| 2026-12-11 | Task #6 | frontend-developer | Phase 1 frontend, F1.1–F1.5, plus owner requests (country dropdown, Eneba-style sidebar, categories menu) | done (header "Store" link missing, see handoff note) |
| 2026-12-11 | Task #7 | team-lead | Phase 1 review, `DECISIONS.md` D47–D55, README, tester note (QA skipped, D51), handoff note | done |
| 2026-12-11 | Task #8 | team-lead | Phase 2 discussion, owner decisions, contract (`api/openapi.yaml`, `dev.docs/api.md`), task files, `DECISIONS.md` D56–D62 | done |
| 2026-12-11 | Task #9 | backend-developer | Phase 2 backend, B2.1–B2.2 (`GET /api/products/{slug}`, handler tests) | done (T2.1 not run) |
| 2026-12-11 | Task #10 | frontend-developer | Phase 2 frontend, F2.1–F2.4, plus owner layout requests (recommended offers, Buy now, hero, info rows) | done (info-row copy open, D65) |
| 2026-12-11 | Task #11 | team-lead | Phase 2 review, `api.md` status, `DECISIONS.md` D63–D67, README | done |
| 2026-12-11 | Task #12 | team-lead | Phase 3 discussion and decisions, contract (`api/openapi.yaml`, `dev.docs/api.md`), task files, `DECISIONS.md` D68–D73 | done |
| 2026-12-11 | Task #13 | qa-tester | Phase 2 QA, T2.1 product detail integration tests (4 of 4 subtests pass against the dev Postgres, no bugs) | done |
| 2026-12-11 | Task #14 | team-lead | Phase 2 close: `api.md` verified, handoff note, README, timeline | done (D65 copy open) |
| 2026-12-11 | Task #15 | backend-developer | Phase 3 backend: B3.1–B3.2, then owner requests B3.3 (shared helpers) and B3.4 (search merged into products and filters, `/api/search` removed) | done |
| 2026-12-12 | Task #16 | frontend-developer | Phase 3 frontend: F3.1–F3.4, then owner requests (Eneba-style search, search moved into the Store, chips, no-match message) | done |
| 2026-12-12 | Task #17 | team-lead | Phase 3 review after owner changes: `api/openapi.yaml`, `dev.docs/api.md`, task notes, `DECISIONS.md` D74–D79 (D70 and D71 superseded), README | done (T3.1 pending) |
| 2026-12-12 | Task #18 | qa-tester | Phase 3 QA, T3.1 search integration tests (6 of 6 subtests pass against the dev Postgres, no product bugs); test-only harness fix in `repository_test.go` (D80) | done |
| 2026-12-12 | Task #19 | team-lead | Phase 3 close: `api.md` verified, handoff note, README, D80 | done |
| 2026-12-12 | Task #20 | team-lead | Phase 4 discussion and decisions, contract (`api/openapi.yaml`, `dev.docs/api.md`), task files, `DECISIONS.md` D81–D88 | done |
| 2026-12-12 | Task #21 | backend-developer | Phase 4 backend: B4.1–B4.4, then B4.5–B4.8 (banner images hosted by the backend) | done |
| 2026-12-12 | Task #22 | frontend-developer | Phase 4 frontend: F4.1–F4.8, plus owner requests (Eneba-style sliders, banners and genre tiles; banners link to `/store`) | done |
| 2026-12-12 | Task #23 | qa-tester | Phase 4 QA, T4.1 home endpoint integration tests (all pass, as reported by the owner) | done |
| 2026-12-12 | Task #24 | team-lead | Phase 4 close: `api.md` status, `DECISIONS.md` D89–D96, handoff note, README, timeline | done (live check pending) |
| 2026-12-12 | Task #25 | team-lead | Phase 5 discussion and decisions, contract (`api/openapi.yaml`, `dev.docs/api.md`), task files, `DECISIONS.md` D97–D103 | done |
| 2026-12-12 | Task #26 | backend-developer | Phase 5 backend: B5.1–B5.4 (`auth` package, request protection, rate limit) | done |
| 2026-12-12 | Task #27 | frontend-developer | Phase 5 frontend: F5.1–F5.4, plus owner request (Eneba-style signed-out header and greeting) | done |
| 2026-12-12 | Task #28 | qa-tester | Phase 5 QA, T5.1 auth integration tests (3 of 3 pass on a temporary local PostgreSQL, no bugs) | done |
| 2026-12-12 | Task #29 | team-lead | Phase 5 close: `api.md` status, `DECISIONS.md` D104–D108, handoff note, README, timeline | done (live check pending, D106 open) |
| 2026-12-13 | Task #30 | orchestrator | Phase 6 discussion and split into 6a and 6b, contract (`api/openapi.yaml`, `dev.docs/api.md`), task files, `DECISIONS.md` D109–D118 | done |
| 2026-12-13 | Task #31 | backend-developer | Phase 6a backend: B6.1–B6.4 (`cart` package, merge at sign-in) | done |
| 2026-12-13 | Task #32 | frontend-developer | Phase 6a frontend: F6.1–F6.5, plus owner requests (`/checkout` and `/payment`, cart dropdown, "Add to cart" on cards, D120) | done |
| 2026-12-13 | Task #33 | qa-tester | Phase 6a QA, T6.1 cart integration tests (3 of 3 pass) and T6.2 browser run, no bugs | done |
| 2026-12-13 | Task #34 | orchestrator | Migration `0008` (`license_keys`, stock follows keys), Phase 6b decisions D121–D125, task files | done |
| 2026-12-13 | Task #35 | backend-developer | Phase 6b backend: B6.5–B6.9 (checkout, orders, `/ws`) | done |
| 2026-12-13 | Task #36 | frontend-developer | Phase 6b frontend: F6.6–F6.11 (payment, keys, orders, live updates) | done |
| 2026-12-13 | Task #37 | orchestrator | Header orders icon removed at the owner's request, `DECISIONS.md` D126–D128, `api.md` status | done |
| 2026-12-13 | Task #38 | qa-tester | Phase 6b QA, T6.3 checkout integration tests (3 of 3 pass) and T6.4 two-tab browser run, no bugs | done |
| 2026-12-13 | Task #39 | orchestrator | Phase 6 close: `api.md` verified, handoff note, README, timeline | done (live check pending) |
| 2026-12-13 | Task #40 | orchestrator | Phase 7 set up as an owner-led review: `dev.docs/task-*.md` say there are no agent tasks | done |
| 2026-12-13 | Task #41 | frontend-developer | Owner requests: endpoints moved into feature folders, categories menu scroll fix, cart button on offers, "Added to cart" pop-up, warnings that close, "Instant refunds" removed | done |
| 2026-12-13 | Task #42 | backend-developer | Owner request: router cleanup (`server.Deps`, grouped `/api` routes) | done |
| 2026-12-13 | Task #43 | orchestrator | Phase 7 close: `DECISIONS.md` D129–D134, handoff note, README, timeline | done (live check pending) |
