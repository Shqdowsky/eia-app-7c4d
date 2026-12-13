package catalog

import (
	"context"
	"errors"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/database"
)

// testPool returns a pool on a new, empty, migrated schema, so these tests
// do not disturb other packages that use the same test database.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	raw := os.Getenv("TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping database integration test")
	}
	ctx := context.Background()

	admin, err := database.Connect(ctx, raw)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(admin.Close)
	if _, err := admin.Exec(ctx, "DROP SCHEMA IF EXISTS catalog_test CASCADE; CREATE SCHEMA catalog_test"); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	// Without this the migration would create the extension inside catalog_test,
	// and the next run would drop it together with the schema.
	if _, err := admin.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS pg_trgm SCHEMA public"); err != nil {
		t.Fatalf("create extension: %v", err)
	}

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is not a URL")
	}
	q := u.Query()
	// public holds the pg_trgm operator classes that migration 0004 needs.
	q.Set("search_path", "catalog_test,public")
	u.RawQuery = q.Encode()

	pool, err := database.Connect(ctx, u.String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return pool
}

// Subtests share one schema and must run in order.
func TestRepository(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := context.Background()

	t.Run("empty catalog", func(t *testing.T) {
		got, err := repo.Filters(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Platforms)+len(got.Regions)+len(got.Genres)+len(got.ProductTypes)+len(got.OperatingSystems) != 0 || got.Price != (PriceRange{Currency: "EUR"}) {
			t.Errorf("filters = %+v", got)
		}
	})

	// Alpha: listed from 500 (the cheaper offers are sold out or inactive).
	// Beta: listed from 1000, a DLC without a genre. Gamma: no available offer, so not listed.
	_, err := pool.Exec(ctx, `
		INSERT INTO sellers (id, name, rating) VALUES (1, 'A', 4.0), (2, 'B', 5.0), (3, 'C', 4.5);
		INSERT INTO products (id, slug, name, description, platform, region, genre, cover_url, release_date, popularity) VALUES
			(1, 'alpha', 'Alpha', 'd', 'Steam', 'Global', 'RPG', '', '2020-01-01', 10),
			(2, 'beta', 'Beta', 'd', 'Xbox', 'Europe', '', 'http://x/b.png', '2022-01-01', 20),
			(3, 'gamma', 'Gamma', 'd', 'Steam', 'Global', 'Puzzle', NULL, '2024-01-01', 30);
		INSERT INTO offers (product_id, seller_id, price_cents, stock_count, active) VALUES
			(1, 1, 500, 1, true), (1, 2, 100, 0, true), (1, 3, 200, 5, false),
			(2, 1, 1000, 1, true), (2, 2, 1500, 1, true),
			(3, 1, 50, 0, true);
		UPDATE products SET operating_systems = '{Windows,Mac}' WHERE id = 1;
		UPDATE products SET product_type = 'DLC', operating_systems = '{Windows}' WHERE id = 2;`)
	if err != nil {
		t.Fatalf("insert fixture: %v", err)
	}

	t.Run("products", func(t *testing.T) {
		base := Params{Sort: "popularity", Page: 1, PageSize: 24}
		tests := []struct {
			name   string
			change func(*Params)
			slugs  string
			total  int
		}{
			{"all", func(*Params) {}, "beta,alpha", 2},
			{"newest", func(p *Params) { p.Sort = "newest" }, "beta,alpha", 2},
			{"price ascending", func(p *Params) { p.Sort = "price_asc" }, "alpha,beta", 2},
			{"platform OR", func(p *Params) { p.Platforms = []string{"Steam", "Xbox"} }, "beta,alpha", 2},
			{"filters AND", func(p *Params) { p.Platforms, p.Regions = []string{"Steam"}, []string{"Europe"} }, "", 0},
			{"price bounds are inclusive", func(p *Params) { p.PriceMin, p.PriceMax = ptr(500), ptr(500) }, "alpha", 1},
			{"country in Europe", func(p *Params) { p.Countries = []string{"Germany"} }, "beta,alpha", 2},
			{"country with only Global", func(p *Params) { p.Countries = []string{"Japan"} }, "alpha", 1},
			{"unknown country", func(p *Params) { p.Countries = []string{"Narnia"} }, "", 0},
			{"product type", func(p *Params) { p.ProductTypes = []string{"DLC"} }, "beta", 1},
			{"operating system OR", func(p *Params) { p.OperatingSystems = []string{"Mac", "Linux"} }, "alpha", 1},
			{"huge price", func(p *Params) { p.PriceMin = ptr(1 << 40) }, "", 0},
			{"unknown value", func(p *Params) { p.Genres = []string{"Nope"} }, "", 0},
			{"second page", func(p *Params) { p.Page, p.PageSize = 2, 1 }, "alpha", 2},
			{"past the end", func(p *Params) { p.Page = 1 << 62 }, "", 2},
			{"q matches a name prefix, ranked by relevance", func(p *Params) { p.Query, p.Sort = "alph", "relevance" }, "alpha", 1},
			{"q matches nothing", func(p *Params) { p.Query, p.Sort = "nonexistent", "relevance" }, "", 0},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				p := base
				tt.change(&p)
				products, total, err := repo.Products(ctx, p)
				if err != nil {
					t.Fatal(err)
				}
				var slugs []string
				for _, product := range products {
					slugs = append(slugs, product.Slug)
				}
				if got := strings.Join(slugs, ","); got != tt.slugs || total != tt.total {
					t.Errorf("got %q total %d, want %q total %d", got, total, tt.slugs, tt.total)
				}
			})
		}

		products, _, err := repo.Products(ctx, Params{Sort: "price_asc", Page: 1, PageSize: 1})
		if err != nil {
			t.Fatal(err)
		}
		want := []Product{{ID: 1, Slug: "alpha", Name: "Alpha", Platform: "Steam", Region: "Global", Genre: "RPG",
			ReleaseDate: "2020-01-01", PriceFromCents: 500, Currency: "EUR", OffersCount: 1}}
		if !reflect.DeepEqual(products, want) {
			t.Errorf("product = %+v, want %+v", products, want)
		}
	})

	t.Run("filters", func(t *testing.T) {
		got, err := repo.Filters(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		want := FilterOptions{
			Platforms:        []FilterValue{{"Steam", 1}, {"Xbox", 1}},
			Regions:          []FilterValue{{"Europe", 1}, {"Global", 1}},
			Genres:           []FilterValue{{"RPG", 1}},
			ProductTypes:     []FilterValue{{"DLC", 1}, {"Game", 1}},
			OperatingSystems: []FilterValue{{"Mac", 1}, {"Windows", 2}},
			Price:            PriceRange{MinCents: 500, MaxCents: 1000, Currency: "EUR"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("filters = %+v, want %+v", got, want)
		}
	})

	t.Run("filters with q scopes the counts to matching products", func(t *testing.T) {
		got, err := repo.Filters(ctx, "alph")
		if err != nil {
			t.Fatal(err)
		}
		want := FilterOptions{
			Platforms: []FilterValue{{"Steam", 1}},
			Regions:   []FilterValue{{"Global", 1}},
			Genres:    []FilterValue{{"RPG", 1}},
			ProductTypes: []FilterValue{
				{"Game", 1},
			},
			OperatingSystems: []FilterValue{{"Mac", 1}, {"Windows", 1}},
			Price:            PriceRange{MinCents: 500, MaxCents: 500, Currency: "EUR"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("filters = %+v, want %+v", got, want)
		}
	})

	t.Run("seed", func(t *testing.T) {
		if _, err := Seed(ctx, pool, false); !errors.Is(err, ErrAlreadySeeded) {
			t.Fatalf("seeding a non-empty catalog: err = %v", err)
		}

		var runs []SeedCounts
		for range 2 {
			counts, err := Seed(ctx, pool, true)
			if err != nil {
				t.Fatalf("Seed: %v", err)
			}
			var stored SeedCounts
			err = pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM products), (SELECT count(*) FROM sellers), (SELECT count(*) FROM offers), (SELECT count(*) FROM sales), (SELECT count(*) FROM banners)").
				Scan(&stored.Products, &stored.Sellers, &stored.Offers, &stored.Sales, &stored.Banners)
			if err != nil {
				t.Fatal(err)
			}
			if stored != counts {
				t.Errorf("stored %+v, reported %+v", stored, counts)
			}
			runs = append(runs, stored)
		}
		var wrong int
		err := pool.QueryRow(ctx, `SELECT count(*) FROM offers o WHERE o.stock_count <>
			(SELECT count(*) FROM license_keys k WHERE k.offer_id = o.id AND k.status = 'available')`).Scan(&wrong)
		if err != nil {
			t.Fatal(err)
		}
		if wrong != 0 {
			t.Errorf("%d offers have a stock_count that differs from their keys", wrong)
		}

		if len(slices.Compact(runs)) != 1 {
			t.Errorf("counts differ between runs: %+v", runs)
		}

		_, total, err := repo.Products(ctx, Params{Sort: "popularity", Page: 1, PageSize: 1})
		if err != nil {
			t.Fatal(err)
		}
		if total != runs[0].Products {
			t.Errorf("listed products = %d, want all %d", total, runs[0].Products)
		}
	})
}
