package constants

// Keep in sync with app/shared/constants.json (constants_test.go fails if they differ).
const (
	EventCartInvalidated   = "cart.invalidated"
	EventOrdersInvalidated = "orders.invalidated"
	AuthCookieName         = "eia_session"
	CartCookieName         = "eia_cart"
)
