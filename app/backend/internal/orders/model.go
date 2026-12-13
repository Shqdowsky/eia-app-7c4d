package orders

import (
	"errors"
	"time"
)

const currencyEUR = "EUR"

// Order is a finished purchase with copies of what was bought, so reseeding does not change it.
type Order struct {
	ID         int64     `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	Method     string    `json:"method"`
	TotalCents int       `json:"total_cents"`
	Currency   string    `json:"currency"`
	Items      []Item    `json:"items"`
}

type Item struct {
	ProductSlug string   `json:"product_slug"`
	Name        string   `json:"name"`
	Platform    string   `json:"platform"`
	Region      string   `json:"region"`
	CoverURL    *string  `json:"cover_url"`
	SellerName  string   `json:"seller_name"`
	PriceCents  int      `json:"price_cents"`
	Quantity    int      `json:"quantity"`
	Keys        []string `json:"keys"`
}

// Line is one cart line at the moment of checkout. Item.Keys is filled once the keys are taken.
type Line struct {
	Item
	OfferID   int64
	ProductID int64
	Active    bool
	Stock     int
}

// Payment is what the user chose, and the total they saw.
type Payment struct {
	Method        string
	TestCard      string
	ExpectedCents int
}

var (
	ErrCartEmpty   = errors.New("there is nothing in the cart to buy")
	ErrCartChanged = errors.New("the cart has changed, check it and try again")
	ErrNotFound    = errors.New("no such order")
)
