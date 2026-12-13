package cart

import "errors"

const currencyEUR = "EUR"

// Cart is the answer of every cart endpoint.
type Cart struct {
	Items      []Item `json:"items"`
	Count      int    `json:"count"`
	TotalCents int    `json:"total_cents"`
	Currency   string `json:"currency"`
}

// Item is one line. The fields tagged db:"-" are calculated by the service, not read.
type Item struct {
	OfferID     int64   `json:"offer_id"`
	ProductSlug string  `json:"product_slug"`
	Name        string  `json:"name"`
	Platform    string  `json:"platform"`
	Region      string  `json:"region"`
	CoverURL    *string `json:"cover_url"`
	SellerName  string  `json:"seller_name"`
	PriceCents  int     `json:"price_cents"`
	Currency    string  `json:"currency"`
	Quantity    int     `json:"quantity"`
	Active      bool    `json:"-"`
	Stock       int     `json:"-"`

	MaxQuantity    int  `json:"max_quantity" db:"-"`
	LineTotalCents int  `json:"line_total_cents" db:"-"`
	Available      bool `json:"available" db:"-"`
}

// Owner names a cart: an account's (UserID) or a guest's (TokenHash), never both.
// The zero value is a guest without a cart.
type Owner struct {
	UserID    int64
	TokenHash []byte
}

// Line is what the limit rules need to know about one offer and one cart.
type Line struct {
	OfferExists bool
	Active      bool
	Stock       int
	Quantity    int // 0 when the offer is not in the cart
	Lines       int // lines in the cart
}

var (
	ErrOfferNotFound = errors.New("no such offer")
	ErrNotInCart     = errors.New("the offer is not in the cart")
	ErrOutOfStock    = errors.New("this offer is sold out")
	ErrQuantityLimit = errors.New("you cannot add more of this offer")
	ErrCartFull      = errors.New("the cart is full")
)
