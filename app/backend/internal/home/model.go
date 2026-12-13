// Package home serves the homepage blocks. Each block is independent of the others.
package home

type Banner struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	ImageURL string `json:"image_url"`
	ThumbURL string `json:"thumb_url"`
	LinkURL  string `json:"link_url"`
}

type Category struct {
	Label string `json:"label"`
	Kind  string `json:"kind"`
	Value string `json:"value"`
	Icon  string `json:"icon"`
}

// CategoryValue is a product type or platform that has a listed product.
type CategoryValue struct {
	Kind  string
	Value string
}

// Product has the same fields as the items of GET /api/products.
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

type Genre struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}
