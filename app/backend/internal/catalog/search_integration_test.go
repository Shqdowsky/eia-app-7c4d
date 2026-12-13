package catalog

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/server"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/search"
)

const witcher3Slug = "the-witcher-3-wild-hunt-steam"

// Subtests share one schema and only read, so they can run in any order.
func TestSearchAPI(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	// Six products match "witcher" with an in-stock offer (the Witcher 3 is the most popular).
	// The Witcher 2 matches too, but only has an inactive and a sold-out offer.
	_, err := pool.Exec(ctx, `
		INSERT INTO sellers (id, name, rating) VALUES (1, 'Alpha', 4.0), (2, 'Beta', 4.5);
		INSERT INTO products (id, slug, name, description, platform, region, genre, release_date, popularity) VALUES
			(1, 'the-witcher-3-wild-hunt-steam', 'The Witcher 3: Wild Hunt', 'd', 'Steam', 'Global', 'RPG', '2015-05-19', 100),
			(2, 'minecraft', 'Minecraft', 'd', 'Steam', 'Global', 'Sandbox', '2011-11-18', 50),
			(3, 'the-witcher-2-assassins-of-kings', 'The Witcher 2: Assassins of Kings', 'd', 'Steam', 'Global', 'RPG', '2011-05-17', 90),
			(4, 'witcher-gwent-pack-1', 'Witcher Gwent Pack 1', 'd', 'Steam', 'Global', 'Card', '2020-01-01', 5),
			(5, 'witcher-gwent-pack-2', 'Witcher Gwent Pack 2', 'd', 'Steam', 'Global', 'Card', '2020-01-01', 4),
			(6, 'witcher-gwent-pack-3', 'Witcher Gwent Pack 3', 'd', 'Steam', 'Global', 'Card', '2020-01-01', 3),
			(7, 'witcher-gwent-pack-4', 'Witcher Gwent Pack 4', 'd', 'Steam', 'Global', 'Card', '2020-01-01', 2),
			(8, 'witcher-gwent-pack-5', 'Witcher Gwent Pack 5', 'd', 'Steam', 'Global', 'Card', '2020-01-01', 1);
		INSERT INTO offers (product_id, seller_id, price_cents, stock_count, active) VALUES
			(1, 1, 3999, 5, true),
			(2, 1, 1999, 9, true),
			(3, 2, 1199, 7, false), (3, 1, 999, 0, true),
			(4, 1, 499, 3, true), (5, 1, 499, 3, true), (6, 1, 499, 3, true), (7, 1, 499, 3, true), (8, 1, 499, 3, true);`)
	if err != nil {
		t.Fatalf("insert fixture: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	catalogHandler := NewHandler(NewService(NewRepository(pool)), logger)
	searchHandler := search.NewHandler(search.NewService(search.NewRepository(pool)), logger)
	router := server.NewRouter(server.Deps{
		Logger:   logger,
		DB:       fakePinger{},
		Catalog:  catalogHandler,
		Suggest:  searchHandler,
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

	// slugs decodes the "items" of a product list or a suggestion list.
	slugs := func(t *testing.T, rec *httptest.ResponseRecorder) []string {
		t.Helper()
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
		}
		var body struct {
			Items []struct {
				Slug string `json:"slug"`
			} `json:"items"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		var out []string
		for _, item := range body.Items {
			out = append(out, item.Slug)
		}
		return out
	}

	t.Run("typo finds The Witcher 3 first", func(t *testing.T) {
		got := slugs(t, get("/api/products?q=wtcher"))
		if len(got) == 0 || got[0] != witcher3Slug {
			t.Errorf("first result = %v, want %s", got, witcher3Slug)
		}
	})

	t.Run("partial word finds The Witcher 3", func(t *testing.T) {
		if got := slugs(t, get("/api/products?q=witch")); !contains(got, witcher3Slug) {
			t.Errorf("results %v do not include %s", got, witcher3Slug)
		}
	})

	t.Run("no match gives empty items and total 0", func(t *testing.T) {
		rec := get("/api/products?q=zzqx")
		if got := slugs(t, rec); len(got) != 0 {
			t.Errorf("results = %v, want none", got)
		}
		if !strings.Contains(rec.Body.String(), `"items":[]`) || !strings.Contains(rec.Body.String(), `"total":0`) {
			t.Errorf("body = %s, want items [] and total 0", rec.Body)
		}
	})

	t.Run("products without an available offer are not found", func(t *testing.T) {
		const hidden = "the-witcher-2-assassins-of-kings"
		for _, path := range []string{"/api/products?q=witcher", "/api/products?q=", "/api/search/suggest?q=witcher"} {
			if got := slugs(t, get(path)); contains(got, hidden) {
				t.Errorf("%s lists %s, which has no available offer", path, hidden)
			}
		}
	})

	t.Run("suggest returns at most 5 with the typo match", func(t *testing.T) {
		got := slugs(t, get("/api/search/suggest?q=wtcher"))
		if len(got) > 5 || !contains(got, witcher3Slug) {
			t.Errorf("suggestions = %v, want at most 5 including %s", got, witcher3Slug)
		}
	})

	t.Run("suggest under 2 characters gives no items", func(t *testing.T) {
		rec := get("/api/search/suggest?q=w")
		if got := slugs(t, rec); len(got) != 0 || !strings.Contains(rec.Body.String(), `"items":[]`) {
			t.Errorf("suggestions = %v, body %s, want items []", got, rec.Body)
		}
	})
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
