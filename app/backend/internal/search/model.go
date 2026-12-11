// Package search ranks products by name, with typo tolerance via pg_trgm.
package search

// Params are the already validated query parameters of GET /api/search.
type Params struct {
	Query    string
	Page     int
	PageSize int
}

type Product struct {
	ID             int64   `json:"id"`
	Slug           string  `json:"slug"`
	Name           string  `json:"name"`
	Platform       string  `json:"platform"`
	Region         string  `json:"region"`
	Genre          string  `json:"genre"`
	CoverURL       *string `json:"cover_url"`
	ReleaseDate    string  `json:"release_date"`
	PriceFromCents int     `json:"price_from_cents"`
	Currency       string  `json:"currency"`
	OffersCount    int     `json:"offers_count"`
}

type ProductList struct {
	Items    []Product `json:"items"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
	Total    int       `json:"total"`
}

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
