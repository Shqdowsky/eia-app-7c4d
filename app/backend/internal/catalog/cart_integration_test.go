package catalog

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/auth"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/cart"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/orders"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/payment"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/constants"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/server"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/realtime"
)

// cartAPI returns a client for the real router (cart, auth and orders) with two offers:
// offer 1 costs 500 with 3 keys (below the limit of 10), offer 2 costs 700 with 5 keys.
func cartAPI(t *testing.T) (call, *pgxpool.Pool) {
	t.Helper()
	pool := testPool(t)
	_, err := pool.Exec(t.Context(), `
		INSERT INTO sellers (id, name, rating) VALUES (1, 'A', 4.0);
		INSERT INTO products (id, slug, name, description, platform, region, genre, release_date) VALUES
			(1, 'alpha', 'Alpha', 'd', 'Steam', 'Global', 'RPG', '2020-01-01'),
			(2, 'beta', 'Beta', 'd', 'Steam', 'Global', 'RPG', '2020-01-01');
		INSERT INTO offers (id, product_id, seller_id, price_cents, stock_count) VALUES
			(1, 1, 1, 500, 0), (2, 2, 1, 700, 0);
		INSERT INTO license_keys (offer_id) SELECT 1 FROM generate_series(1, 3);
		INSERT INTO license_keys (offer_id) SELECT 2 FROM generate_series(1, 5)`)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	authService := auth.NewService(auth.NewRepository(pool), testSecret)
	cartHandler := cart.NewHandler(cart.NewService(cart.NewRepository(pool), realtime.NewHub()), authService, logger, false)
	authHandler := auth.NewHandler(authService, logger, false, cartHandler.MergeOnSignIn)
	ordersHandler := orders.NewHandler(orders.NewService(orders.NewRepository(pool), payment.Simulated{}, realtime.NewHub()), auth.UserID, logger)
	router := server.NewRouter(server.Deps{
		Logger:   logger,
		DB:       fakePinger{},
		Catalog:  NewHandler(nil, logger),
		Suggest:  fakeSearch{},
		Home:     fakeHome{},
		Auth:     authHandler,
		Cart:     cartHandler,
		Orders:   ordersHandler,
		Live:     http.NotFoundHandler(),
		Media:    http.NotFoundHandler(),
		Frontend: http.NotFoundHandler(),
	})

	return func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}, pool
}

// readCart expects a 200 and returns the cart in it.
func readCart(t *testing.T, rec *httptest.ResponseRecorder) cart.Cart {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var got cart.Cart
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func cartCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == constants.CartCookieName {
			return c
		}
	}
	t.Fatalf("response sets no cart cookie: status = %d, body %s", rec.Code, rec.Body)
	return nil
}

func TestCartGuest(t *testing.T) {
	api, _ := cartAPI(t)
	guest := cartCookie(t, api(http.MethodPost, "/api/cart/items", `{"offer_id":1}`, nil))

	tests := []struct {
		name, method, path, body string
		lines, quantity, total   int
	}{
		{"read back", http.MethodGet, "/api/cart", "", 1, 1, 500},
		{"change the quantity", http.MethodPatch, "/api/cart/items/1", `{"quantity":3}`, 1, 3, 1500},
	}
	for _, tt := range tests {
		got := readCart(t, api(tt.method, tt.path, tt.body, guest))
		if len(got.Items) != tt.lines || got.Items[0].Quantity != tt.quantity || got.TotalCents != tt.total {
			t.Errorf("%s: cart = %+v", tt.name, got)
		}
	}

	over := api(http.MethodPatch, "/api/cart/items/1", `{"quantity":4}`, guest)
	if over.Code != http.StatusConflict || !strings.Contains(over.Body.String(), `"code":"quantity_limit"`) {
		t.Errorf("over the stock: status = %d, body %s", over.Code, over.Body)
	}

	if got := readCart(t, api(http.MethodDelete, "/api/cart/items/1", "", guest)); len(got.Items) != 0 || got.TotalCents != 0 {
		t.Errorf("remove: cart = %+v", got)
	}
}

func TestCartMergeOnLogin(t *testing.T) {
	api, _ := cartAPI(t)
	account := register(t, api)
	readCart(t, api(http.MethodPost, "/api/cart/items", `{"offer_id":1}`, account))
	readCart(t, api(http.MethodPost, "/api/cart/items", `{"offer_id":1}`, account))

	guest := cartCookie(t, api(http.MethodPost, "/api/cart/items", `{"offer_id":1}`, nil))
	readCart(t, api(http.MethodPost, "/api/cart/items", `{"offer_id":2}`, guest))

	login := api(http.MethodPost, "/api/auth/login", credentials, guest)
	if login.Code != http.StatusOK {
		t.Fatalf("login: status = %d, body %s", login.Code, login.Body)
	}
	if c := cartCookie(t, login); c.Value != "" || c.MaxAge >= 0 {
		t.Error("login did not clear the guest cookie")
	}

	got := readCart(t, api(http.MethodGet, "/api/cart", "", authCookie(t, login)))
	if len(got.Items) != 2 ||
		got.Items[0].OfferID != 1 || got.Items[0].Quantity != 2 ||
		got.Items[1].OfferID != 2 || got.Items[1].Quantity != 1 {
		t.Errorf("merged cart = %+v", got)
	}
}

func TestCartUnavailableOffer(t *testing.T) {
	api, pool := cartAPI(t)
	guest := cartCookie(t, api(http.MethodPost, "/api/cart/items", `{"offer_id":1}`, nil))
	readCart(t, api(http.MethodPost, "/api/cart/items", `{"offer_id":2}`, guest))

	if _, err := pool.Exec(t.Context(), "UPDATE offers SET active = false WHERE id = 2"); err != nil {
		t.Fatal(err)
	}

	got := readCart(t, api(http.MethodGet, "/api/cart", "", guest))
	if len(got.Items) != 2 || !got.Items[0].Available || got.Items[1].Available {
		t.Fatalf("cart = %+v", got)
	}
	if got.TotalCents != 500 || got.Count != 1 {
		t.Errorf("total = %d, count = %d; want 500, 1", got.TotalCents, got.Count)
	}
}
