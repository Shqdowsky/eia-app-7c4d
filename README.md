# eia-app-7c4d

A game-key marketplace demo in Eneba's style: a Go API, a React app and PostgreSQL. Live: https://eia-app-7c4d.onrender.com/

**Payment is simulated.** No money moves, no card details are entered, and every key is a made-up `DEMO-` key. This is a student project and is not connected to Eneba.

## What it does

- **Browse:** a homepage built from API blocks, a store with filters and sorting, typo-tolerant search with suggestions, and product pages that compare sellers.
- **Accounts:** register and sign in with email and password.
- **Cart:** kept on the server for guests and accounts; a guest's cart moves into the account at sign-in.
- **Buying:** a simulated payment (a test card that succeeds or is declined, PayPal, bank transfer), then the keys and the order history.
- **Live updates:** the cart and orders in other tabs update over a WebSocket.

## Architecture

One Go server serves the API, the WebSocket and the built React app from a single origin.

```mermaid
flowchart LR
	B["Browser: React, Redux Toolkit, RTK Query"]
	subgraph S["Go server (chi)"]
		A["JSON API /api/*"]
		W["WebSocket /ws"]
		F["Built frontend and banner images"]
	end
	D[("PostgreSQL")]
	B -->|"HTTP, sign-in cookie"| A
	B --- W
	B -->|"HTTP"| F
	A --> D
	A -->|"invalidation events after a commit"| W
```

| Folder | What is in it |
|---|---|
| `app/backend` | Go server and seed command; one package per domain under `internal/` |
| `app/frontend` | React, TypeScript, Tailwind; one folder per feature under `src/features/` |
| `app/shared` | Constants and design tokens used by both |
| `api/openapi.yaml` | API contract; summary in [dev.docs/api.md](dev.docs/api.md) |
| `build/package` | Dockerfile (Render, with a Neon database) |

## Run it locally

You need Go 1.27.5, Node 22.13 or newer and PostgreSQL (tested with 16) with the `pg_trgm` extension available.

1. Create an empty database.
2. Create `.env` in the repository root. Never commit it.

```
DATABASE_URL=postgres://USER:PASSWORD@localhost:5432/DBNAME
JWT_SECRET=at-least-32-random-bytes
```

`openssl rand -base64 48` makes a suitable secret. Optional: `PORT` (default 8080) and `MEDIA_BASE_URL` (put in front of image paths).

3. Fill the database and start the server. Migrations run by themselves.

```
cd app/backend
go run ./cmd/seed
go run ./cmd/server
```

`go run ./cmd/seed -reset` replaces the catalog.

4. In a second terminal, start the frontend and open the address it prints (usually http://localhost:5173).

```
cd app/frontend
npm ci
npm run dev
```

To serve everything from the Go server instead, run `npm run build` and open http://localhost:8080.

### Trying a purchase

There is no seeded test account: register your own with any made-up email. On the payment page, choose the card method and then the succeeding or the declined test card.

## Tests

```
cd app/backend
go test -p 1 ./...

cd app/frontend
npm run lint
npm run typecheck
npm test
```

Database tests are skipped unless `TEST_DATABASE_URL` is set in the shell. Use a database you do not mind changing.

## Known limitations

- Payments and keys are simulated.
- There is no CI pipeline (D51).
- Signing out does not invalidate a copied sign-in token; it expires after 24 hours (D7).
- The sign-in attempt limit can probably be bypassed on the live site (D106). The cart endpoints have no rate limit (D117).
- Live updates work for one server instance only (D127).
- The order list is not paginated (D123).
- Cart warnings close after 2 seconds, which is short for some readers (D131).
- On free hosting the first request after a quiet period is slow and can fail once (D25).
- The branding, layout and some wording copy Eneba's, for this demo only (D26).
- Not checked in Firefox, Safari or with a screen reader.

## How it was built

In phases, with AI agents and the owner's review. Choices and shortcuts are in [DECISIONS.md](DECISIONS.md), phase handoff notes in [docs/phase-notes/](docs/phase-notes/), task briefs in `dev.docs/`, results in `status/` and agent logs in [ai-logs/](ai-logs/).
