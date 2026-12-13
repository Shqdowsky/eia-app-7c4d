# Phase 6: Cart, checkout, key delivery, live sync: handoff note

Branch `feature/phase-6-cart-checkout`. Written on 2026-12-13.

## Goal

A signed-in user can buy a game from start to finish and see the key later in their orders.

The phase was built in two parts (D109): 6a is the cart, the cart page and the payment page; 6b is simulated payment, key delivery, orders and live updates.

## What changed

- **Backend** (`app/backend`):
	- 6a: migration `0007` (carts); `internal/cart` with `GET /api/cart` and add, change and remove; a guest cart in the `eia_cart` cookie that moves into the account at sign-in.
	- 6b: migration `0008` (`license_keys`; `offers.stock_count` follows the available keys) and `0009` (`orders`, `order_items`); `internal/payment` (simulated), `internal/orders` (`POST /api/checkout`, `GET /api/orders`, `GET /api/orders/{id}`) and `internal/realtime` (`GET /ws`). New dependency `github.com/coder/websocket`.
- **Frontend** (`app/frontend`): the header cart icon and its dropdown; the cart page `/checkout` and the payment page `/payment`; `/orders`, `/orders/{id}` and `/orders/{id}/keys` ("Get your product"); a socket middleware that refetches the cart and orders.
- **Docs:** `api/openapi.yaml`, `dev.docs/`, `DECISIONS.md` (D109–D128), `status/`, `README.md`.

## Acceptance criteria

| Criterion | Status |
|---|---|
| A signed-in user buys a game and sees the key later in order history | Met. T6.3, T6.4, and checked by hand by the owner. |
| Two people buying the last key never both get it | Met. T6.3. |
| A failed payment changes nothing | Met. T6.3. |
| Out of stock at checkout shows a clean error | Met. T6.3. |
| A change in one tab updates another without reload | Met. T6.4, two tabs of one browser. |
| Reconnecting refetches | Met in frontend unit tests with a fake socket. **Not tried in a browser.** |
| Full Playwright journey: search, product, cart, pay, key, history | **Partly.** T6.2 and T6.4 cover it from the product page. Search is not part of the run. |
| CI pipeline | **Not met.** CI is still missing (D51). |

## Test results

- **T6.1** (`cart_integration_test.go`): 3 of 3 tests pass. No bugs found.
- **T6.2** (one browser run, guest cart to payment page after sign-up): pass.
- **T6.3** (`checkout_integration_test.go`): 3 of 3 tests pass; the last-key test also 10 times in a row. No bugs found.
- **T6.4** (one browser run, two tabs): pass.
- **Backend:** with a temporary local PostgreSQL, `gofmt`, `go vet` and `go test -count=1 -p 1 ./...` pass with no skips.
- **Frontend:** lint, typecheck, 202 tests and the build pass.
- **Not checked in a browser:** declined card, reconnect, narrow screens during T6.4, Firefox, Safari, screen readers.

## Changes from the plan

- The cart is a dropdown under the header icon instead of a drawer, and the cart page is `/checkout` with payment at `/payment` (D120).
- There are no card fields: the card method offers a succeeding and a declined test card (D116, D122).
- Keys are created in advance and the offer's stock is their number (D121).
- Checkout marks keys sold inside one transaction; nothing is reserved beforehand (D127).
- Orders open from the account menu only, with no header icon (D126).
- Product cards gained "Add to cart" (D120).

## Open items

1. **Attempt limit and `X-Forwarded-For`** (D106, from Phase 5). Verify on the live site.
2. **Cart endpoints have no rate limit** (D117).
3. **A planted guest cookie** could expose a guest cart until login (D119).
4. **A real payment provider** would need reserved keys and a second transaction (D127).
5. **`/ws`** has no connection limit and works for one server instance (D127).
6. **Copied Eneba layout and wording** (D104, D115, D125). Revisit before any wider release.
7. **CI is still missing** (D51).
8. **Test accounts in the dev database:** delete the leftover `f5-check-…@example.com` and `f6-check-…@example.com` accounts and their carts.
9. **Live check after deploy:** not done.

## To do on deploy

- Migrations `0007`–`0009` run at server start. `0008` creates one DEMO key for every unit of stock already in the database.
- `JWT_SECRET` must be set on the host (from Phase 5).

## Suggested commit message

Part of the phase is already committed on this branch. This covers the remaining changes.

```
Phase 6b: checkout, license keys, orders and live updates

Add license keys that drive offer stock, a simulated payment and
checkout, the orders pages and /ws cache invalidation. Add the checkout
integration tests (T6.3), record D119-D128 and add the Phase 6 handoff
note.

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Draft PR description

**Phase 6: Cart, checkout, key delivery, live sync** (`feature/phase-6-cart-checkout` into `development`)

Adds a server-side cart for guests and accounts, checkout with a simulated payment, delivery of demo keys, order pages, and live cart and order updates over a WebSocket.

No money moves and no card details are entered. Migration `0008` creates a key for every unit of stock when the server starts. Not done: CI (D51), and a live check after deploy. Not checked in a browser: declined card, reconnect, Firefox, Safari. See `DECISIONS.md` D109–D128 and `docs/phase-notes/phase-6-cart-checkout.md`.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
