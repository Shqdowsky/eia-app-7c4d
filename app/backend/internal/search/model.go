// Package search ranks header-search suggestions by product name, with typo tolerance via pg_trgm.
// The product list search moved into GET /api/products' own q parameter (D74).
package search

type SuggestItem struct {
	ID             int64  `json:"id"`
	Slug           string `json:"slug"`
	Name           string `json:"name"`
	Platform       string `json:"platform"`
	PriceFromCents int    `json:"price_from_cents"`
	Currency       string `json:"currency"`
}

type Suggestions struct {
	Items []SuggestItem `json:"items"`
}
