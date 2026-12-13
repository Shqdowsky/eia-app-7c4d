# Eneba-style game key marketplace

A web marketplace for digital game keys, built as an internship assignment: a Go API, a React app and PostgreSQL. You can browse the store, search, compare sellers, fill a cart, pay and receive your keys.

**Live demo:** https://eia-app-7c4d.onrender.com/ (free hosting, so the first request after a quiet period is slow)

> This is a demo and is not connected to Eneba. Payment is simulated: no money moves, no card details are entered, and every key is a made-up `DEMO-` key.

## Features

- **Homepage** made of independent blocks: banners, best sellers, popular products, categories and genres.
- **Store** with filters, sorting and pagination.
- **Search** that tolerates typos, with suggestions as you type.
- **Product pages** that compare the offers of several sellers.
- **Accounts** with email and password.
- **Cart** for guests and signed-in users. A guest's cart moves into the account at sign-in.
- **Checkout** with a simulated payment, then the keys on screen and in your order history.
- **Live updates:** the cart and orders in your other tabs update without a reload.

## How it works

- **Server-side cart.** The server stores only offer ids and quantities. Prices, availability and totals are calculated on every read, so they are never stale.
- **Stock is the number of keys.** Each unit of stock is a row in `license_keys`, and database triggers keep an offer's stock equal to its unsold keys.
- **A key is never sold twice.** Checkout runs in one transaction and takes keys with `FOR UPDATE SKIP LOCKED`. A declined payment changes nothing.
- **Orders keep their own copy** of names, prices and keys, so later catalog changes do not alter them.
- **Sign-in** uses a 24-hour signed token in an httpOnly cookie. Passwords are hashed with bcrypt, and requests that change data are checked for their origin.
- **The WebSocket carries no data.** It only tells the browser what to fetch again.

## Tech stack

| Part | Choice |
|---|---|
| Frontend | React, TypeScript, Vite, Tailwind CSS, React Router, Redux Toolkit with RTK Query |
| Backend | Go, chi, pgx with plain SQL, goose migrations, golang-jwt, coder/websocket |
| Database | PostgreSQL with `pg_trgm` |
| Tests | Go `testing`, Vitest and Testing Library, Playwright CLI for browser checks |
| Hosting | Docker on Render, database on Neon |

### Try a purchase

There is no test account: register with any made-up email. On the payment page, choose the card method and then the succeeding or the declined test card.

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

## API

| Endpoints | Purpose |
|---|---|
| `GET /api/products`, `GET /api/products/{slug}`, `GET /api/filters` | Catalog |
| `GET /api/search/suggest` | Search suggestions |
| `GET /api/home/*` | Homepage blocks |
| `POST /api/auth/register`, `/login`, `/logout`, `GET /api/me` | Accounts |
| `GET /api/cart`, `POST /api/cart/items`, `PATCH` and `DELETE /api/cart/items/{offer_id}` | Cart |
| `POST /api/checkout`, `GET /api/orders`, `GET /api/orders/{id}` | Buying and orders (sign-in needed) |
| `GET /ws` | Live updates (sign-in needed) |
| `GET /healthz` | Health check |

Details are in [dev.docs/api.md](dev.docs/api.md).

## Known limitations

- Payments and keys are simulated.
- There is no CI pipeline.
- Signing out does not invalidate a copied sign-in token. It expires after 24 hours.
- The sign-in attempt limit can probably be bypassed on the live site, and the cart endpoints have no rate limit.
- Live updates work with one server instance only.
- The order list is not paginated.
- Cart warnings close after 2 seconds, which is short for some readers.
- The branding, layout and some wording copy Eneba's, for this demo only.
- Not checked in Firefox, Safari or with a screen reader.

## How it was built

The project was built in phases with AI agents, directed and reviewed by the owner.

- [PROJECT_PLAN.md](PROJECT_PLAN.md): the original plan
- [DECISIONS.md](DECISIONS.md): every decision and shortcut, with reasons
- [docs/phase-notes/](docs/phase-notes/): a handoff note for each phase
- [ai-logs/](ai-logs/): agent logs
