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
- Status: built (B1.6 done, 2026-12-10; no QA test yet)
- Auth: public
- What it lists: products with at least one active offer in stock. `price_from_cents` is the cheapest such offer; the price filter and price sort use it.
- Query (all optional):
  - `platform`, `region`, `genre`: repeat the parameter for several values (`platform=Steam&platform=Xbox`). Values are the exact display text from `/api/filters`. Several values of one filter are OR; different filters are AND. An unknown value matches nothing (empty list, no error).
  - `product_type`, `os`: same rules. Product types: `Game`, `DLC`, `Software`, `Game points`, `eGift Cards`, `Gaming eCards`, `Subscription`, `Direct Top-up`. Operating systems: `Windows`, `Mac`, `Linux`. A product can have several operating systems or none (console games, cards, top-ups), and matches if it has any of the chosen ones.
  - `country`: products that activate in that country: `Global` everywhere, plus `Europe` in European countries or `United States` in the US. Values come from `/api/filters`. Several countries are OR.
  - `price_min`, `price_max`: integer cents, inclusive. `price_min` must not be greater than `price_max`.
  - An empty `sort`, `price_min`, `price_max`, `page` or `page_size` counts as not given.
- `genre` is `""` for products that are not a game or DLC, and `platform` is `""` for products tied to no platform (software, eGift cards, top-ups).
  - `sort`: `popularity` (default, highest first), `newest` (latest `release_date` first), `price_asc`, `price_desc`. Ties are ordered by `id`.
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
- Used by: filter sidebar in the Store page
- Tasks: B1.5, B1.7, F1.2, F1.3, T1.2

### GET /api/products/{slug}
- Phase: 2
- Status: verified (T2.1 passed against the dev Postgres, 2026-12-11; frontend F2.1–F2.4 done)
- Auth: public
- Path: `slug`, the product's slug (as in `/api/products`). Any other value is a 404, never a 400.
- What it lists: the product and its offers that are **active and in stock**. Inactive offers and offers with `stock_count` 0 are left out, not shown as sold out.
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

### GET /api/search
- Phase: 3
- Status: planned
- Auth: public
- Query: `q` (required): trimmed; blank or longer than 100 characters gives 400 `invalid_parameter`. `page` (default 1), `page_size` (default 24, max 60).
- Matching: a product matches when its name starts with `q` (case-insensitive), or when `q` is similar to one of its words (trigram word similarity of at least 0.4). So `wtcher` finds "The Witcher 3: Wild Hunt" and `witch` finds it too. Characters `%` and `_` in `q` are literal.
- Ranking: name starts with `q` first, then similarity (highest first), then `popularity` (highest first), then `id`.
- Scope: products with at least one active, in-stock offer, as in the Store (D37). Non-game products are included.
- Response 200: the same shape as `GET /api/products` (`items`, `page`, `page_size`, `total`). The header search opens `/search?q=` and shows these results.
- Errors: 400 `invalid_parameter` for a blank or too-long `q`, or a bad `page` or `page_size`.
- Used by: search results page (`/search`)
- Tasks: B3.1, B3.2, F3.3, T3.1

### GET /api/search/suggest
- Phase: 3
- Status: planned
- Auth: public
- Query: `q` (optional). Trimmed; fewer than 2 characters, or missing, returns an empty list (no error).
- Matching and ranking: the same as `GET /api/search`.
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
