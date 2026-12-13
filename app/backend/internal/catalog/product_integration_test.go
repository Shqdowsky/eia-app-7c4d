package catalog

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/server"
)

type fakePinger struct{}

func (fakePinger) Ping(context.Context) error { return nil }

// fakeSearch satisfies server.Suggest; this suite does not exercise /api/search/suggest.
type fakeSearch struct{}

func (fakeSearch) Suggest(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) }

// fakeHome satisfies server.Home; the homepage routes are not exercised here.
type fakeHome struct{ server.Home }

// fakeAuth satisfies server.Auth; the account routes are not exercised here.
type fakeAuth struct{ server.Auth }

// RequireAuth is called while the router is built, so it cannot be left nil.
func (fakeAuth) RequireAuth(next http.Handler) http.Handler { return next }

type fakeOrders struct{}

func (fakeOrders) Checkout(http.ResponseWriter, *http.Request) {}
func (fakeOrders) List(http.ResponseWriter, *http.Request)     {}
func (fakeOrders) Get(http.ResponseWriter, *http.Request)      {}

type fakeCart struct{}

func (fakeCart) Get(http.ResponseWriter, *http.Request)         {}
func (fakeCart) Add(http.ResponseWriter, *http.Request)         {}
func (fakeCart) SetQuantity(http.ResponseWriter, *http.Request) {}
func (fakeCart) Remove(http.ResponseWriter, *http.Request)      {}

// Subtests share one schema and must run in order.
func TestProductDetailAPI(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	// three-offers: 900, 500, 700 cents, all in stock and active.
	// mixed-stock: one inactive, one sold out, one in stock at 300.
	// sold-out: only an inactive and a sold-out offer.
	_, err := pool.Exec(ctx, `
		INSERT INTO sellers (id, name, rating) VALUES (1, 'Alpha', 4.0), (2, 'Beta', 4.5), (3, 'Gamma', 3.5);
		INSERT INTO products (id, slug, name, description, platform, region, genre, release_date) VALUES
			(1, 'three-offers', 'Three Offers', 'd', 'Steam', 'Global', 'RPG', '2020-01-01'),
			(2, 'mixed-stock', 'Mixed Stock', 'd', 'Steam', 'Global', 'RPG', '2020-01-01'),
			(3, 'sold-out', 'Sold Out', 'd', 'Steam', 'Global', 'RPG', '2020-01-01');
		INSERT INTO offers (product_id, seller_id, price_cents, stock_count, active) VALUES
			(1, 1, 900, 1, true), (1, 2, 500, 1, true), (1, 3, 700, 1, true),
			(2, 1, 100, 5, false), (2, 2, 200, 0, true), (2, 3, 300, 4, true),
			(3, 1, 100, 5, false), (3, 2, 200, 0, true);`)
	if err != nil {
		t.Fatalf("insert fixture: %v", err)
	}

	handler := NewHandler(NewService(NewRepository(pool)), slog.New(slog.NewTextHandler(io.Discard, nil)))
	router := server.NewRouter(server.Deps{
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		DB:       fakePinger{},
		Catalog:  handler,
		Suggest:  fakeSearch{},
		Home:     fakeHome{},
		Auth:     fakeAuth{},
		Cart:     fakeCart{},
		Orders:   fakeOrders{},
		Live:     http.NotFoundHandler(),
		Media:    http.NotFoundHandler(),
		Frontend: http.NotFoundHandler(),
	})
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	t.Run("unknown slug is 404", func(t *testing.T) {
		rec := get("/api/products/no-such-game")
		var body struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode body %s: %v", rec.Body, err)
		}
		if rec.Code != http.StatusNotFound || body.Error.Code != "not_found" || body.Error.Message != "product not found" {
			t.Errorf("status %d, body %s; want 404 not_found \"product not found\"", rec.Code, rec.Body)
		}
	})

	tests := []struct {
		name       string
		slug       string
		wantPrices []int // nil means no offers
		wantFrom   *int
	}{
		{"offers cheapest first", "three-offers", []int{500, 700, 900}, ptr(500)},
		{"inactive and sold-out offers are left out", "mixed-stock", []int{300}, ptr(300)},
		{"no offer left gives empty offers and null price", "sold-out", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get("/api/products/" + tt.slug)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
			}
			var body struct {
				PriceFromCents *int `json:"price_from_cents"`
				Offers         []struct {
					PriceCents int `json:"price_cents"`
				} `json:"offers"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}

			var prices []int
			for _, o := range body.Offers {
				prices = append(prices, o.PriceCents)
			}
			if !slices.Equal(prices, tt.wantPrices) {
				t.Errorf("offer prices = %v, want %v", prices, tt.wantPrices)
			}
			if len(tt.wantPrices) == 0 && !strings.Contains(rec.Body.String(), `"offers":[]`) {
				t.Errorf("offers is not []: %s", rec.Body)
			}
			if (body.PriceFromCents == nil) != (tt.wantFrom == nil) ||
				(tt.wantFrom != nil && *body.PriceFromCents != *tt.wantFrom) {
				t.Errorf("price_from_cents = %v, want %v", body.PriceFromCents, tt.wantFrom)
			}
		})
	}
}
