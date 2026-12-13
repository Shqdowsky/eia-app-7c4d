# API overview

Written by the team-lead after each phase discussion. The frontend-developer reads this to know which endpoints exist and where to fetch data from. The formal contract is `api/openapi.yaml`; this file is the readable summary and must match it. If they differ, `api/openapi.yaml` wins and the team-lead fixes this file.

## Conventions

- **Paths:** domain endpoints live under `/api`. `/healthz` and `/ws` are at the root. In development the Vite dev server proxies `/api`, `/ws` and `/healthz` to the Go server (default `http://localhost:8080`). In production one Go server serves everything on one origin, so there is no CORS.
- **Format:** JSON, UTF-8.
- **Errors:** every error response has this shape. `code` is stable, snake_case and meant for code; `message` is meant for people.

```json
{ "error": { "code": "not_found", "message": "resource not found" } }
```

- **Unknown API paths:** `/api/<anything unknown>` returns a JSON 404 in the error shape above, never the HTML page. Other unknown GET paths return the SPA `index.html` (the frontend router shows its own 404 page).
- **Lists:** paginated lists use `page` (from 1) and `page_size`, and return `{ "items": [...], "page", "page_size", "total" }`. `total` counts all matches, not just this page.
- **Money:** integer cents plus a currency code (for example `price_cents: 1999`, `currency: "EUR"`).
- **Timestamps:** RFC 3339, UTC.
- **Auth (Phase 5):** JWT in an httpOnly cookie named `eia_session`. The frontend never reads it.
- **Shared constants:** values both sides must agree on (event names, cookie name) live in `app/shared/constants.json`.

## Endpoints

Status values: `planned` (agreed, not built), `built` (backend done), `verified` (tested by QA).

### GET /healthz
- Phase: 0
- Status: built (checked by hand on the live site, 2026-12-10; no automated QA test yet)
- Auth: public
- Response 200: `{ "status": "ok", "db": "ok" }`
- Response 503: `{ "status": "error", "db": "error" }` (the database ping failed)
- Used by: footer status in the layout ("API: ok"), deploy checks
- Tasks: B0.3, F0.4, T0.1, T0.3

### GET /api/products
- Phase: 1
- Status: verified (T1.2 not run; `q` checked by T3.1 on 2026-12-12; the rest built, B1.6)
- Auth: public
- What it lists: products with at least one active offer in stock. `price_from_cents` is the cheapest such offer; the price filter and price sort use it.
- Query (all optional):
  - `q` (Phase 3): free text. Trimmed; blank counts as not given; longer than 100 characters is 400 `invalid_parameter`. A product matches when its name starts with `q` (case-insensitive), or when `q` is similar to one of its words (trigram word similarity of at least 0.4), so `wtcher` finds "The Witcher 3: Wild Hunt". `%`, `_` and `\` in `q` are literal. The same matching applies to `GET /api/filters`.
  - `platform`, `region`, `genre`: repeat the parameter for several values (`platform=Steam&platform=Xbox`). Values are the exact display text from `/api/filters`. Several values of one filter are OR; different filters are AND. An unknown value matches nothing (empty list, no error).
  - `product_type`, `os`: same rules. Product types: `Game`, `DLC`, `Software`, `Game points`, `eGift Cards`, `Gaming eCards`, `Subscription`, `Direct Top-up`. Operating systems: `Windows`, `Mac`, `Linux`. A product can have several operating systems or none (console games, cards, top-ups), and matches if it has any of the chosen ones.
  - `country`: products that activate in that country: `Global` everywhere, plus `Europe` in European countries or `United States` in the US. Values come from `/api/filters`. Several countries are OR.
  - `price_min`, `price_max`: integer cents, inclusive. `price_min` must not be greater than `price_max`.
  - An empty `sort`, `price_min`, `price_max`, `page` or `page_size` counts as not given.
- `genre` is `""` for products that are not a game or DLC, and `platform` is `""` for products tied to no platform (software, eGift cards, top-ups).
  - `sort`: `popularity` (default, highest first; with `q` and no `sort` the default is `relevance`: name starts with `q`, then similarity, then popularity, then id; `relevance` cannot be sent explicitly), `newest` (latest `release_date` first), `price_asc`, `price_desc`. Ties are ordered by `id`.
  - `page` (default 1), `page_size` (default 24, values above 60 become 60).
- Response 200:

```json
{
	"items": [
		{
			"id": 12,
			"slug": "the-witcher-3-wild-hunt-steam",
			"name": "The Witcher 3: Wild Hunt",
			"platform": "Steam",
			"region": "Global",
			"genre": "RPG",
			"cover_url": null,
			"release_date": "2015-05-19",
			"price_from_cents": 599,
			"currency": "EUR",
			"offers_count": 4
		}
	],
	"page": 1,
	"page_size": 24,
	"total": 148
}
```

- Errors: 400 `invalid_parameter` for an unknown `sort`, a non-integer or negative number, `page < 1`, `page_size < 1`, or `price_min > price_max`; the message names the parameter. A page past the last one is not an error: `items` is empty and `total` is correct.
- Used by: Store page (`/store`). Each product card links to `/products/:slug` (Phase 2).
- Tasks: B1.3, B1.4, B1.7, F1.2, F1.4, F1.5, T1.2, T1.3

### GET /api/filters
- Phase: 1
- Status: built (B1.6 done, 2026-12-10; no QA test yet)
- Auth: public
- Response 200: values with counts, sorted alphabetically, over all listed products (counts do not change with the current selection):

```json
{
	"platforms": [{ "value": "Steam", "count": 41 }],
	"regions": [{ "value": "Global", "count": 90 }],
	"genres": [{ "value": "RPG", "count": 22 }],
	"countries": [{ "value": "Germany", "count": 120 }],
	"product_types": [{ "value": "Game", "count": 144 }],
	"operating_systems": [{ "value": "Windows", "count": 90 }],
	"price": { "min_cents": 199, "max_cents": 6999, "currency": "EUR" }
}
```

- Products with an empty `genre` or `platform` are not counted in those lists. A country's count is the number of products that activate there.
- Empty catalog: empty lists and `price` of `0`, `0`, `"EUR"`.
- Phase 3: takes the same optional `q` as `/api/products`. With `q`, counts and the price range cover only the matching products.
- Errors: 400 `invalid_parameter` when `q` is longer than 100 characters.
- Used by: filter sidebar in the Store page
- Tasks: B1.5, B1.7, B3.4, F1.2, F1.3, F3.2, F3.4, T1.2, T3.1

### GET /api/products/{slug}
- Phase: 2
- Status: verified (T2.1 passed against the dev Postgres, 2026-12-11; frontend F2.1–F2.4 done)
- Auth: public
- Path: `slug`, the product's slug (as in `/api/products`). Any other value is a 404, never a 400.
- What it lists: the product and its offers that are **active and in stock**. Inactive offers and offers with `stock_count` 0 are left out, not shown as sold out. `stock_count` is the number of the offer's unsold license keys (D121).
- Offers are sorted by `price_cents` (cheapest first), then by `seller_name`, then by `id`.
- A product with no in-stock offer still opens: `offers` is `[]` and `price_from_cents` is `null`. The Store never lists such products, so this is reached only by a direct link.
- Response 200:

```json
{
	"id": 12,
	"slug": "the-witcher-3-wild-hunt-steam",
	"name": "The Witcher 3: Wild Hunt",
	"description": "An open-world RPG set in a dark fantasy world...",
	"platform": "Steam",
	"region": "Global",
	"genre": "RPG",
	"product_type": "Game",
	"operating_systems": ["Windows"],
	"cover_url": null,
	"release_date": "2015-05-19",
	"price_from_cents": 599,
	"currency": "EUR",
	"offers": [
		{ "id": 31, "seller_name": "KeyVault", "seller_rating": 4.7, "price_cents": 599, "currency": "EUR", "stock_count": 12 }
	]
}
```

- `platform` and `genre` can be empty strings, and `operating_systems` can be `[]`, as in `/api/products`. Show nothing for an empty value.
- Errors: 404 `not_found` (`message`: "product not found") for an unknown slug.
- Used by: product page (`/products/:slug`), reached from a product card
- Tasks: B2.1, B2.2, F2.1, F2.2, F2.3, F2.4, T2.1

### GET /api/search/suggest
- Phase: 3
- Status: verified (T3.1 passed against the dev Postgres, 2026-12-12)
- Auth: public
- Query: `q` (optional). Trimmed; fewer than 2 characters, or missing, returns an empty list (no error).
- Matching and ranking: the same as `GET /api/products?q=` (relevance order).
- Note: `GET /api/search` (a full result list) was removed in Phase 3 (D74). Search results live on the Store page: `/store?q=<text>`.
- Response 200:

```json
{
	"items": [
		{ "id": 12, "slug": "the-witcher-3-wild-hunt-steam", "name": "The Witcher 3: Wild Hunt", "platform": "Steam", "price_from_cents": 599, "currency": "EUR" }
	]
}
```

- At most 5 items. `platform` is `""` for products tied to no platform.
- Used by: header search suggestions (debounced while typing)
- Tasks: B3.1, B3.2, F3.1, F3.2, T3.1

### Homepage blocks (Phase 4)

Each homepage block has its own endpoint and is fetched on its own, so one failing block never breaks the others. Home lists return `{ "items": [...] }` only (no `page` or `total`). Product items are the same `ProductSummary` as in `GET /api/products`, so the Store's product card is reused. Only listed products (an active offer in stock, D37) appear.

### GET /api/home/banners
- Phase: 4
- Status: built
- Auth: public
- Response 200: active banners in `position` order, then `id`:

```json
{
	"items": [
		{ "id": 1, "title": "Top Steam deals", "image_url": "http://localhost:5173/banners/banner-1.jpg", "thumb_url": "http://localhost:5173/banners/banner-1-thumb.jpg", "link_url": "/store?platform=Steam&sort=price_asc" }
	]
}
```

- `image_url` is the full-size image (1500:400), shown when the banner is open. `thumb_url` is the small image (200:400), shown when it is closed. `title` is the images' accessible name. `link_url` is a site path and never changes.
- `image_url` and `thumb_url` are `MEDIA_BASE_URL` followed by the stored path. If `MEDIA_BASE_URL` is unset or empty, they are relative (`/banners/banner-1.jpg`).
- The images are served by the backend at `GET` and `HEAD /banners/*`, with `Cache-Control: public, max-age=3600`. A missing image is 404 `not_found`.
- Used by: banner strip on the homepage
- Tasks: B4.1, B4.2, B4.3, B4.4, F4.1, F4.2, B4.5, B4.6, B4.7, B4.8, F4.7, F4.8, T4.1

### GET /api/home/categories
- Phase: 4
- Status: built
- Auth: public
- Response 200: product types first (Game, DLC, Software, Game points, eGift Cards, Gaming eCards, Subscription, Direct Top-up), then platforms (Steam, Xbox, PlayStation, Nintendo, EA App, Epic Games). Only values that have a listed product are returned, so up to 14 items:

```json
{
	"items": [
		{ "label": "Game", "kind": "type", "value": "Game", "icon": "game" },
		{ "label": "Steam", "kind": "platform", "value": "Steam", "icon": "steam" }
	]
}
```

- A `type` item opens `/store?product_type=<value>`, a `platform` item opens `/store?platform=<value>` (one filter only). `icon` is a slug; the frontend maps it to its own drawing. Slugs: `game`, `dlc`, `software`, `game-points`, `egift-card`, `gaming-ecard`, `subscription`, `top-up`, `steam`, `xbox`, `playstation`, `nintendo`, `ea-app`, `epic-games`.
- Used by: category slider on the homepage
- Tasks: B4.3, B4.4, F4.1, F4.3, T4.1

### GET /api/home/best-sellers
- Phase: 4
- Status: built
- Auth: public
- Query (optional): `product_type` (one value, for example `eGift Cards`; an unknown value gives an empty list), `limit` (default 10, values above 20 become 20; not an integer or below 1 is 400 `invalid_parameter`).
- Ranking: total sold quantity (highest first), then `popularity`, then `id`. Products with no sales come after the ones with sales, ordered by popularity.
- Response 200: `{ "items": [ProductSummary, ...] }`, best selling first.
- Used by: "Recommended for you" (`limit=5`, no type), "Best selling eGift Cards" (`product_type=eGift Cards`, `limit=15`), "Best selling gift cards" (`product_type=Gaming eCards`, `limit=15`)
- Tasks: B4.1, B4.2, B4.3, B4.4, F4.1, F4.4, T4.1

### GET /api/home/popular
- Phase: 4
- Status: built
- Auth: public
- Query (optional): `product_type` and `limit`, as in best-sellers.
- Ranking: `popularity` (highest first), then `id`.
- Response 200: `{ "items": [ProductSummary, ...] }`
- Used by: "Top games by popularity" (`product_type=Game`, `limit=15`)
- Tasks: B4.3, B4.4, F4.1, F4.4, T4.1

### GET /api/home/genres
- Phase: 4
- Status: built
- Auth: public
- Response 200: genres that have a listed product, most products first, then by name. Products with an empty genre are not counted:

```json
{ "items": [{ "value": "RPG", "count": 22 }] }
```

- Used by: genre squares at the bottom of the homepage (each opens `/store?genre=<value>`)
- Tasks: B4.3, B4.4, F4.1, F4.5, T4.1

### Authentication (Phase 5)

A signed token (HS256, 24 h) in the httpOnly cookie `eia_session`, `SameSite=Lax`, `Secure` in production. JavaScript never sees it. A user is `{ "id": 1, "email": "a@example.com" }`. An `Origin` header for another host on a `POST` here is 403 `bad_origin`.

### POST /api/auth/register
- Phase: 5
- Status: built
- Auth: public
- Body (`application/json`): `{ "email": "...", "password": "..." }`. The email is trimmed and lower-cased; the password is 8 to 72 bytes.
- Response 201: the user, and the cookie is set (you are signed in).
- Errors: 400 `invalid_parameter`, 409 `email_taken`, 415 `unsupported_media_type`, 429 `too_many_requests` (10 per minute per IP).
- Used by: register page
- Tasks: B5.1, B5.2, B5.3, B5.4, F5.1, F5.2, T5.1

### POST /api/auth/login
- Phase: 5
- Status: built
- Auth: public
- Body: as for register.
- Response 200: the user, and the cookie is set.
- Errors: 400 `invalid_parameter`, 401 `invalid_credentials` (same for an unknown email and a wrong password), 415, 429.
- Used by: log in page
- Tasks: B5.2, B5.3, B5.4, F5.1, F5.2, T5.1

### POST /api/auth/logout
- Phase: 5
- Status: built
- Auth: public
- No body.
- Response 204: the cookie is cleared.
- Used by: header account menu
- Tasks: B5.2, B5.3, F5.1, F5.3, T5.1

### GET /api/me
- Phase: 5
- Status: built
- Auth: signed-in
- Response 200: the user.
- Errors: 401 `unauthorized`.
- Used by: header and protected pages
- Tasks: B5.2, B5.3, F5.1, F5.3, F5.4, T5.1

### Cart (Phase 6a)

The server holds the cart. A signed-in user gets the account's cart; a guest gets the cart named by the httpOnly cookie `eia_cart` (`SameSite=Lax`, `Secure` in production, 30 days, renewed on each change). An invalid or expired sign-in counts as a guest, so no cart endpoint answers 401. Every endpoint returns the whole cart:

```json
{
	"items": [
		{
			"offer_id": 31,
			"product_slug": "the-witcher-3-wild-hunt-steam",
			"name": "The Witcher 3: Wild Hunt",
			"platform": "Steam",
			"region": "Global",
			"cover_url": null,
			"seller_name": "KeyVault",
			"price_cents": 599,
			"currency": "EUR",
			"quantity": 2,
			"max_quantity": 10,
			"line_total_cents": 1198,
			"available": true
		}
	],
	"count": 2,
	"total_cents": 1198,
	"currency": "EUR"
}
```

- Lines are in the order they were added. Prices are current on every read.
- `available` is `false` when the offer is inactive or has less stock than `quantity`. Such a line is kept, and left out of `count` and `total_cents`.
- `max_quantity` is the lower of 10 and the stock, or 0 when the offer is inactive or sold out.
- Login and registration merge the guest cart into the account's cart (higher quantity wins, all lines kept) and clear `eia_cart`.
- Writes: an `Origin` header for another host is 403 `bad_origin`; a body must be `application/json` (415).

### GET /api/cart
- Phase: 6
- Status: verified (T6.1 and T6.2, 2026-12-13)
- Auth: public
- Response 200: the cart. With no cart yet: `items` `[]`, `count` 0, `total_cents` 0, `currency` `"EUR"`; nothing is created.
- Used by: header cart icon and its dropdown, `/checkout` (cart page), `/payment`
- Tasks: B6.1, B6.2, F6.1, F6.2, T6.1

### POST /api/cart/items
- Phase: 6
- Status: verified (T6.1 and T6.2, 2026-12-13)
- Auth: public
- Body: `{ "offer_id": 31 }`. Adds one; a new line starts at 1.
- Response 200: the cart.
- Errors: 400 `invalid_parameter`, 403, 404 `not_found` (no such offer), 409 `out_of_stock` (inactive or sold out), 409 `quantity_limit`, 409 `cart_full` (20 lines), 415.
- Used by: "Add to cart" and "Buy now" on the product page, "+" in the cart
- Tasks: B6.2, F6.3, T6.1, T6.2

### PATCH /api/cart/items/{offer_id}
- Phase: 6
- Status: verified (T6.1 and T6.2, 2026-12-13)
- Auth: public
- Body: `{ "quantity": 3 }` (1 or more; removing is `DELETE`).
- Response 200: the cart.
- Errors: 400, 403, 404 `not_found` (not in the cart), 409 `out_of_stock`, 409 `quantity_limit`, 415.
- Used by: quantity controls
- Tasks: B6.2, F6.2, T6.1

### DELETE /api/cart/items/{offer_id}
- Phase: 6
- Status: verified (T6.1 and T6.2, 2026-12-13)
- Auth: public
- Response 200: the cart, also when the line was not there.
- Errors: 400, 403.
- Used by: remove buttons
- Tasks: B6.2, F6.2, T6.1

### Checkout, orders and live updates (Phase 6b)

Payment is simulated: no money moves and no card details are ever sent. An order keeps its own copy of names, prices and keys, so it does not change when the catalog is reseeded:

```json
{
	"id": 7,
	"created_at": "2026-12-13T12:00:00Z",
	"method": "card",
	"total_cents": 1198,
	"currency": "EUR",
	"items": [
		{
			"product_slug": "the-witcher-3-wild-hunt-steam",
			"name": "The Witcher 3: Wild Hunt",
			"platform": "Steam",
			"region": "Global",
			"cover_url": null,
			"seller_name": "KeyVault",
			"price_cents": 599,
			"quantity": 2,
			"keys": ["DEMO-1A2B3-4C5D6-7E8F9", "DEMO-0F1E2-D3C4B-5A697"]
		}
	]
}
```

### POST /api/checkout
- Phase: 6
- Status: verified (T6.3 and T6.4, 2026-12-13)
- Auth: signed-in
- Body (`application/json`): `{ "method": "card" | "paypal" | "bank", "test_card": "success" | "declined", "expected_total_cents": 1198 }`. `test_card` is required for `card` and ignored otherwise. `expected_total_cents` is the cart total the user saw.
- Buys the available lines of the account's cart. In one transaction it takes the keys, runs the simulated payment, writes the order and removes the bought lines. Unavailable lines stay in the cart. A failure changes nothing.
- Response 201: the order.
- Errors: 400 `invalid_parameter`, 401, 403 `bad_origin`, 415, 402 `payment_declined`, 409 `cart_empty` (no available line), 409 `cart_changed` (the total differs, or a line can no longer be filled).
- Used by: "Pay" on `/payment`
- Tasks: B6.6, F6.7, T6.3

### GET /api/orders
- Phase: 6
- Status: verified (T6.3 and T6.4, 2026-12-13)
- Auth: signed-in
- Response 200: `{ "items": [Order] }`, the user's orders, newest first. Not paginated.
- Used by: `/orders` (the list)
- Tasks: B6.7, F6.9, T6.3

### GET /api/orders/{id}
- Phase: 6
- Status: verified (T6.3 and T6.4, 2026-12-13)
- Auth: signed-in
- Response 200: the order.
- Errors: 401, 404 `not_found` (unknown id, or another user's order).
- Used by: order page (`/orders/{id}`) and "Get your product" (`/orders/{id}/keys`)
- Tasks: B6.7, F6.8, F6.11, T6.3

### GET /ws
- Phase: 6
- Status: verified (T6.4, 2026-12-13)
- Auth: signed-in (the sign-in cookie on the handshake, otherwise 401); a foreign `Origin` is 403.
- WebSocket, server to client only. Messages are `{ "type": "cart.invalidated" }` or `{ "type": "orders.invalidated" }` (names from `app/shared/constants.json`), sent after the change is committed to every open connection of that user. They carry no data: the client refetches.
- The server pings to drop dead connections. Messages missed while disconnected are not resent, so the client refetches after each reconnect.
- Used by: cart and orders live updates
- Tasks: B6.8, F6.10, T6.4

<!--
Template for each endpoint:

### GET /api/example
- Phase: N
- Status: planned
- Auth: public | signed-in
- Query: `name` (type, required/optional), ...
- Response 200: `{ "field": "type" }`
- Errors: 400, 404, ...
- Used by: page or component that fetches it
- Tasks: B1.2, F1.3
-->
