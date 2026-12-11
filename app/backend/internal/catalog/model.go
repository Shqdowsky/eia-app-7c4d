// Package catalog is the store listing: products, their offers and the filter values.
package catalog

const currencyEUR = "EUR"

// Params are the already validated query parameters of GET /api/products.
// A nil price means that the bound was not given.
type Params struct {
	Query            string
	Platforms        []string
	Regions          []string
	Genres           []string
	Countries        []string
	ProductTypes     []string
	OperatingSystems []string
	PriceMin         *int
	PriceMax         *int
	Sort             string
	Page             int
	PageSize         int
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

type ProductDetail struct {
	ID               int64          `json:"id"`
	Slug             string         `json:"slug"`
	Name             string         `json:"name"`
	Description      string         `json:"description"`
	Platform         string         `json:"platform"`
	Region           string         `json:"region"`
	Genre            string         `json:"genre"`
	ProductType      string         `json:"product_type"`
	OperatingSystems []string       `json:"operating_systems"`
	CoverURL         *string        `json:"cover_url"`
	ReleaseDate      string         `json:"release_date"`
	PriceFromCents   *int           `json:"price_from_cents"`
	Currency         string         `json:"currency"`
	Offers           []ProductOffer `json:"offers"`
}

type ProductOffer struct {
	ID           int64   `json:"id"`
	SellerName   string  `json:"seller_name"`
	SellerRating float64 `json:"seller_rating"`
	PriceCents   int     `json:"price_cents"`
	Currency     string  `json:"currency"`
	StockCount   int     `json:"stock_count"`
}

type FilterValue struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

type PriceRange struct {
	MinCents int    `json:"min_cents"`
	MaxCents int    `json:"max_cents"`
	Currency string `json:"currency"`
}

type FilterOptions struct {
	Platforms        []FilterValue `json:"platforms"`
	Regions          []FilterValue `json:"regions"`
	Genres           []FilterValue `json:"genres"`
	Countries        []FilterValue `json:"countries"`
	ProductTypes     []FilterValue `json:"product_types"`
	OperatingSystems []FilterValue `json:"operating_systems"`
	Price            PriceRange    `json:"price"`
}
