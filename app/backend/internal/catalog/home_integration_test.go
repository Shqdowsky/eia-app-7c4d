package catalog

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/home"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/server"
)

// Subtests share one schema and only read, so they can run in any order.
func TestHomeAPI(t *testing.T) {
	pool := testPool(t)

	// Product 5 has the most sales and popularity, but no available offer.
	// Product 3 is the most popular listed one and has no sales.
	_, err := pool.Exec(t.Context(), `
		INSERT INTO banners (title, image_url, thumb_url, link_url, position, active) VALUES
			('second', '/b.jpg', '/b-t.jpg', '/store', 2, true),
			('hidden', '/h.jpg', '/h-t.jpg', '/store', 0, false),
			('first', '/a.jpg', '/a-t.jpg', '/store', 1, true);
		INSERT INTO sellers (id, name, rating) VALUES (1, 'Alpha', 4.0), (2, 'Beta', 4.5);
		INSERT INTO products (id, slug, name, description, platform, region, genre, product_type, release_date, popularity) VALUES
			(1, 'a', 'A', 'd', 'Steam', 'Global', 'RPG', 'Game', '2020-01-01', 10),
			(2, 'b', 'B', 'd', 'Xbox', 'Global', 'RPG', 'Game', '2020-01-01', 30),
			(3, 'c', 'C', 'd', 'Steam', 'Global', 'Action', 'Game', '2020-01-01', 100),
			(4, 'd', 'D', 'd', 'Steam', 'Global', '', 'eGift Cards', '2020-01-01', 20),
			(5, 'e', 'E', 'd', 'Nintendo', 'Global', 'Horror', 'DLC', '2020-01-01', 999);
		INSERT INTO offers (product_id, seller_id, price_cents, stock_count, active) VALUES
			(1, 1, 100, 1, true), (2, 1, 100, 1, true), (3, 1, 100, 1, true), (4, 1, 100, 1, true),
			(5, 1, 100, 0, true), (5, 2, 100, 5, false);
		INSERT INTO sales (product_id, quantity) VALUES (1, 1), (2, 2), (2, 3), (4, 3), (5, 50);`)
	if err != nil {
		t.Fatalf("insert fixture: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	homeHandler := home.NewHandler(home.NewService(home.NewRepository(pool), ""), logger)
	catalogHandler := NewHandler(NewService(NewRepository(pool)), logger)
	router := server.NewRouter(server.Deps{
		Logger:   logger,
		DB:       fakePinger{},
		Catalog:  catalogHandler,
		Suggest:  fakeSearch{},
		Home:     homeHandler,
		Auth:     fakeAuth{},
		Cart:     fakeCart{},
		Orders:   fakeOrders{},
		Live:     http.NotFoundHandler(),
		Media:    http.NotFoundHandler(),
		Frontend: http.NotFoundHandler(),
	})

	tests := []struct {
		name, path string
		want       []string
	}{
		{"banners: active only, by position", "banners", []string{"first", "second"}},
		{"best sellers: by units sold, unsold last, unavailable never", "best-sellers", []string{"b", "d", "a", "c"}},
		{"best sellers: product_type", "best-sellers?product_type=Game", []string{"b", "a", "c"}},
		{"best sellers: limit", "best-sellers?limit=2", []string{"b", "d"}},
		{"popular: by popularity", "popular", []string{"c", "b", "d", "a"}},
		{"popular: product_type", "popular?product_type=eGift%20Cards", []string{"d"}},
		{"popular: limit", "popular?limit=2", []string{"c", "b"}},
		{"categories: types then platforms, listed only", "categories", []string{"Game", "eGift Cards", "Steam", "Xbox"}},
		{"genres: counts, most first, no empty", "genres", []string{"RPG 2", "Action 1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/home/"+tt.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
			}
			// Each endpoint fills only its own fields.
			var body struct {
				Items []struct {
					Title, Slug, Value string
					Count              int
				}
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			var got []string
			for _, item := range body.Items {
				key := item.Title + item.Slug + item.Value
				if item.Count != 0 {
					key = fmt.Sprintf("%s %d", key, item.Count)
				}
				got = append(got, key)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
