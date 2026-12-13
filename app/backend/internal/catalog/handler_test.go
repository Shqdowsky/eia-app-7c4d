package catalog

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeRepository struct {
	products  []Product
	total     int
	detail    ProductDetail
	options   FilterOptions
	err       error
	got       Params
	gotSlug   string
	gotFilter string
}

func (f *fakeRepository) Products(_ context.Context, p Params) ([]Product, int, error) {
	f.got = p
	return f.products, f.total, f.err
}

func (f *fakeRepository) Product(_ context.Context, slug string) (ProductDetail, error) {
	f.gotSlug = slug
	if f.err != nil {
		return ProductDetail{}, f.err
	}
	return f.detail, nil
}

func (f *fakeRepository) Filters(_ context.Context, query string) (FilterOptions, error) {
	f.gotFilter = query
	return f.options, f.err
}

func newTestHandler(repo Repository) *Handler {
	return NewHandler(NewService(repo), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func serve(handler http.HandlerFunc, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

// serveProduct goes through a router so {slug} is available via chi.URLParam, as in production.
func serveProduct(handler http.HandlerFunc, target string) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Get("/api/products/{slug}", handler)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestListProductsParams(t *testing.T) {
	defaults := Params{Sort: "popularity", Page: 1, PageSize: 24}

	tests := []struct {
		name  string
		query string
		want  Params
	}{
		{"defaults", "", defaults},
		{"empty values are ignored", "platform=&region=%20&sort=&page=&page_size=&price_min=", defaults},
		{"all parameters", "platform=Steam&platform=%20Xbox%20&region=Europe&genre=RPG&country=Spain&product_type=Game%20points&os=Linux&price_min=0&price_max=500&sort=price_desc&page=2&page_size=10",
			Params{Platforms: []string{"Steam", "Xbox"}, Regions: []string{"Europe"}, Genres: []string{"RPG"},
				Countries: []string{"Spain"}, ProductTypes: []string{"Game points"}, OperatingSystems: []string{"Linux"},
				PriceMin: ptr(0), PriceMax: ptr(500), Sort: "price_desc", Page: 2, PageSize: 10}},
		{"page size is clamped", "page_size=500", Params{Sort: "popularity", Page: 1, PageSize: 60}},
		{"bytes Postgres rejects are replaced", "genre=%00&genre=%ff",
			Params{Genres: []string{"�", "�"}, Sort: "popularity", Page: 1, PageSize: 24}},
		{"q defaults sort to relevance", "q=%20witcher%20",
			Params{Query: "witcher", Sort: "relevance", Page: 1, PageSize: 24}},
		{"blank q behaves as absent", "q=%20%20", defaults},
		{"an explicit sort wins over the q default", "q=witcher&sort=newest",
			Params{Query: "witcher", Sort: "newest", Page: 1, PageSize: 24}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepository{}
			rec := serve(newTestHandler(repo).ListProducts, "/api/products?"+tt.query)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
			}
			if !reflect.DeepEqual(repo.got, tt.want) {
				t.Errorf("params = %+v, want %+v", repo.got, tt.want)
			}
		})
	}
}

func TestListProductsInvalid(t *testing.T) {
	tests := []struct {
		query     string
		parameter string
	}{
		{"sort=cheapest", "sort"},
		{"price_min=abc", "price_min"},
		{"price_min=-1", "price_min"},
		{"price_max=1.5", "price_max"},
		{"price_max=-1", "price_max"},
		{"price_min=10&price_max=5", "price_min"},
		{"page=0", "page"},
		{"page=x", "page"},
		{"page=99999999999999999999", "page"},
		{"page_size=0", "page_size"},
		{"page_size=ten", "page_size"},
		{"q=" + strings.Repeat("a", 101), "q"},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			rec := serve(newTestHandler(&fakeRepository{}).ListProducts, "/api/products?"+tt.query)

			body := rec.Body.String()
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", rec.Code)
			}
			if !strings.Contains(body, `"code":"invalid_parameter"`) || !strings.Contains(body, tt.parameter) {
				t.Errorf("body = %s, want invalid_parameter naming %s", body, tt.parameter)
			}
		})
	}
}

func TestFiltersQuery(t *testing.T) {
	repo := &fakeRepository{options: FilterOptions{Price: PriceRange{Currency: "EUR"}}}
	rec := serve(newTestHandler(repo).Filters, "/api/filters?q=%20witcher%20")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if repo.gotFilter != "witcher" {
		t.Errorf("q reached the repository as %q, want it trimmed", repo.gotFilter)
	}

	rec = serve(newTestHandler(&fakeRepository{}).Filters, "/api/filters?q="+strings.Repeat("a", 101))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400 for a too-long q", rec.Code)
	}
}

func TestGetProduct(t *testing.T) {
	t.Run("200 with offers", func(t *testing.T) {
		repo := &fakeRepository{detail: ProductDetail{
			ID: 12, Slug: "a-steam", Name: "A", Description: "d", Platform: "Steam", Region: "Global", Genre: "RPG",
			ProductType: "Game", OperatingSystems: []string{"Windows"}, ReleaseDate: "2015-05-19",
			Offers: []ProductOffer{
				{ID: 31, SellerName: "KeyVault", SellerRating: 4.7, PriceCents: 599, Currency: "EUR", StockCount: 12},
			},
		}}
		rec := serveProduct(newTestHandler(repo).Product, "/api/products/a-steam")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
		}
		if repo.gotSlug != "a-steam" {
			t.Errorf("slug reached the service as %q, want a-steam", repo.gotSlug)
		}
		want := `{"id":12,"slug":"a-steam","name":"A","description":"d","platform":"Steam","region":"Global","genre":"RPG","product_type":"Game","operating_systems":["Windows"],"cover_url":null,"release_date":"2015-05-19","price_from_cents":599,"currency":"EUR","offers":[{"id":31,"seller_name":"KeyVault","seller_rating":4.7,"price_cents":599,"currency":"EUR","stock_count":12}]}`
		if got := strings.TrimSpace(rec.Body.String()); got != want {
			t.Errorf("body = %s\nwant %s", got, want)
		}
	})

	t.Run("200 with no offers", func(t *testing.T) {
		repo := &fakeRepository{detail: ProductDetail{ID: 1, Slug: "empty", Name: "Empty"}}
		rec := serveProduct(newTestHandler(repo).Product, "/api/products/empty")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
		}
		want := `{"id":1,"slug":"empty","name":"Empty","description":"","platform":"","region":"","genre":"","product_type":"","operating_systems":[],"cover_url":null,"release_date":"","price_from_cents":null,"currency":"EUR","offers":[]}`
		if got := strings.TrimSpace(rec.Body.String()); got != want {
			t.Errorf("body = %s\nwant %s", got, want)
		}
	})

	t.Run("404 for an unknown slug", func(t *testing.T) {
		repo := &fakeRepository{err: ErrProductNotFound}
		rec := serveProduct(newTestHandler(repo).Product, "/api/products/nope")

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
		want := `{"error":{"code":"not_found","message":"product not found"}}`
		if got := strings.TrimSpace(rec.Body.String()); got != want {
			t.Errorf("body = %s\nwant %s", got, want)
		}
	})

	t.Run("500 on repository error", func(t *testing.T) {
		repo := &fakeRepository{err: errors.New("secret detail")}
		rec := serveProduct(newTestHandler(repo).Product, "/api/products/a")

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("body leaked the internal error: %s", rec.Body)
		}
	})
}

func TestResponses(t *testing.T) {
	product := Product{
		ID: 12, Slug: "a-steam", Name: "A", Platform: "Steam", Region: "Global", Genre: "RPG",
		ReleaseDate: "2015-05-19", PriceFromCents: 599, Currency: "EUR", OffersCount: 4,
	}
	full := &fakeRepository{
		products: []Product{product},
		total:    148,
		options: FilterOptions{
			Platforms: []FilterValue{{Value: "Steam", Count: 41}},
			Price:     PriceRange{MinCents: 199, MaxCents: 6999, Currency: "EUR"},
		},
	}
	empty := &fakeRepository{options: FilterOptions{Price: PriceRange{Currency: "EUR"}}}
	broken := &fakeRepository{err: errors.New("secret detail")}

	tests := []struct {
		name    string
		handler http.HandlerFunc
		status  int
		want    string
	}{
		{"products", newTestHandler(full).ListProducts, 200,
			`{"items":[{"id":12,"slug":"a-steam","name":"A","platform":"Steam","region":"Global","genre":"RPG","cover_url":null,"release_date":"2015-05-19","price_from_cents":599,"currency":"EUR","offers_count":4}],"page":1,"page_size":24,"total":148}`},
		{"no products", newTestHandler(empty).ListProducts, 200,
			`{"items":[],"page":1,"page_size":24,"total":0}`},
		{"filters", newTestHandler(full).Filters, 200,
			`{"platforms":[{"value":"Steam","count":41}],"regions":[],"genres":[],"countries":[],"product_types":[],"operating_systems":[],"price":{"min_cents":199,"max_cents":6999,"currency":"EUR"}}`},
		{"empty filters", newTestHandler(empty).Filters, 200,
			`{"platforms":[],"regions":[],"genres":[],"countries":[],"product_types":[],"operating_systems":[],"price":{"min_cents":0,"max_cents":0,"currency":"EUR"}}`},
		{"products error", newTestHandler(broken).ListProducts, 500,
			`{"error":{"code":"internal_error","message":"internal server error"}}`},
		{"filters error", newTestHandler(broken).Filters, 500,
			`{"error":{"code":"internal_error","message":"internal server error"}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(tt.handler, "/api/products")

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.want {
				t.Errorf("body = %s\nwant %s", got, tt.want)
			}
		})
	}
}
