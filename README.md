# eia-app-7c4d: Phase 6, Cart, checkout and key delivery

Branch `feature/phase-6-cart-checkout`. A game-key marketplace in Eneba's style (Go API, React app, PostgreSQL). Live: https://eia-app-7c4d.onrender.com/

Phase 6 adds buying. Phase 5 (accounts) is closed: [docs/phase-notes/phase-5-auth.md](docs/phase-notes/phase-5-auth.md).

**Goal:** a signed-in user can buy a game from start to finish and see the key later in their orders.

**Status:** closed, see [docs/phase-notes/phase-6-cart-checkout.md](docs/phase-notes/phase-6-cart-checkout.md). CI is still missing (D51), and the live site is not checked yet.

**Payment is simulated.** No money moves, no card details are entered, and every key is a made-up `DEMO-` key.

## Sign-in secret

The server does not start without `JWT_SECRET` (at least 32 bytes), which signs the sign-in cookie. Generate one with:

```
openssl rand -base64 48
```

Put it in `.env` as `JWT_SECRET=...` for local development, and set it in the environment of the live site. Never commit it.

## What was built

- **Cart:** kept on the server for guests and accounts; a guest's cart moves into the account at sign-in (D110–D112).
- **Checkout:** the cart page at `/checkout` and the payment page at `/payment`, with a test card that succeeds or is declined, PayPal and bank transfer (D120, D122).
- **Keys:** created in advance, one per unit of stock (D121).
- **Orders:** "My orders" in the account menu, an order page and "Get your product" with the keys (D123, D125, D126).
- **Live updates:** the cart and orders in other tabs update over a WebSocket (D124).

The endpoints are in [dev.docs/api.md](dev.docs/api.md).

## Tasks

Task details are in `dev.docs/`. Results are reported in `status/`.

### Backend ([task-backend.md](dev.docs/task-backend.md))

| Task | What | Status |
|---|---|---|
| B6.1 | Migration `0007`: carts | done |
| B6.2 | `internal/cart` and its endpoints | done |
| B6.3 | Merge at sign-in, guest cart cleanup | done |
| B6.4 | Cart tests | done |
| B6.5 | Migration `0009`: orders | done |
| B6.6 | Simulated payment and checkout | done |
| B6.7 | Reading orders | done |
| B6.8 | Live updates (`/ws`) | done |
| B6.9 | Checkout, order and socket tests | done |

### Frontend ([task-frontend.md](dev.docs/task-frontend.md))

| Task | What | Status |
|---|---|---|
| F6.1 | Cart endpoints and state | done |
| F6.2 | Header cart | done |
| F6.3 | "Add to cart" and "Buy now" | done |
| F6.4 | Cart page | done |
| F6.5 | Payment page | done |
| F6.6 | Checkout and order endpoints | done |
| F6.7 | Paying | done |
| F6.8 | "Get your product" page | done |
| F6.9 | Orders list | done |
| F6.10 | Live updates | done |
| F6.11 | Order page | done |

### Tester ([task-tester.md](dev.docs/task-tester.md))

| Task | What | Status |
|---|---|---|
| T6.1 | Cart integration tests | done |
| T6.2 | One browser run, cart to payment page | done |
| T6.3 | Checkout integration tests | done |
| T6.4 | One browser run, buying in two tabs | done |
