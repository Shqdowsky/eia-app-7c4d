package home

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeRepository struct {
	banners  []Banner
	values   []CategoryValue
	products []Product
	genres   []Genre
	err      error

	calls    int
	gotType  string
	gotLimit int
}

func (f *fakeRepository) Banners(context.Context) ([]Banner, error) {
	return f.banners, f.err
}

func (f *fakeRepository) CategoryValues(context.Context) ([]CategoryValue, error) {
	return f.values, f.err
}

func (f *fakeRepository) BestSellers(_ context.Context, productType string, limit int) ([]Product, error) {
	f.calls++
	f.gotType, f.gotLimit = productType, limit
	return f.products, f.err
}

func (f *fakeRepository) Popular(ctx context.Context, productType string, limit int) ([]Product, error) {
	return f.BestSellers(ctx, productType, limit)
}

func (f *fakeRepository) Genres(context.Context) ([]Genre, error) {
	return f.genres, f.err
}

func newTestHandler(repo Repository) *Handler {
	return NewHandler(NewService(repo, ""), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func serve(handler http.HandlerFunc, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestResponses(t *testing.T) {
	full := newTestHandler(&fakeRepository{
		banners: []Banner{{ID: 1, Title: "T", ImageURL: "/i.jpg", ThumbURL: "/t.jpg", LinkURL: "/store"}},
		// Out of order on purpose: the service fixes the order.
		values: []CategoryValue{{"platform", "Steam"}, {"type", "Game"}, {"platform", ""}},
		products: []Product{{ID: 12, Slug: "a-steam", Name: "A", Platform: "Steam", Region: "Global", Genre: "RPG",
			ReleaseDate: "2015-05-19", PriceFromCents: 599, Currency: "EUR", OffersCount: 4}},
		genres: []Genre{{Value: "RPG", Count: 22}},
	})
	empty := newTestHandler(&fakeRepository{})
	broken := newTestHandler(&fakeRepository{err: errors.New("secret detail")})

	product := `{"items":[{"id":12,"slug":"a-steam","name":"A","platform":"Steam","region":"Global","genre":"RPG","cover_url":null,"release_date":"2015-05-19","price_from_cents":599,"currency":"EUR","offers_count":4}]}`
	noItems := `{"items":[]}`
	failed := `{"error":{"code":"internal_error","message":"internal server error"}}`

	tests := []struct {
		name    string
		handler http.HandlerFunc
		status  int
		want    string
	}{
		{"banners", full.Banners, 200, `{"items":[{"id":1,"title":"T","image_url":"/i.jpg","thumb_url":"/t.jpg","link_url":"/store"}]}`},
		{"categories", full.Categories, 200, `{"items":[{"label":"Game","kind":"type","value":"Game","icon":"game"},{"label":"Steam","kind":"platform","value":"Steam","icon":"steam"}]}`},
		{"best sellers", full.BestSellers, 200, product},
		{"popular", full.Popular, 200, product},
		{"genres", full.Genres, 200, `{"items":[{"value":"RPG","count":22}]}`},
		{"no banners", empty.Banners, 200, noItems},
		{"no categories", empty.Categories, 200, noItems},
		{"no best sellers", empty.BestSellers, 200, noItems},
		{"no popular", empty.Popular, 200, noItems},
		{"no genres", empty.Genres, 200, noItems},
		{"banners error", broken.Banners, 500, failed},
		{"categories error", broken.Categories, 500, failed},
		{"best sellers error", broken.BestSellers, 500, failed},
		{"popular error", broken.Popular, 500, failed},
		{"genres error", broken.Genres, 500, failed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(tt.handler, "/api/home/x")

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.want {
				t.Errorf("body = %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestProductParams(t *testing.T) {
	tests := []struct {
		query     string
		wantType  string
		wantLimit int // 0 means a 400 without a repository call
	}{
		{"", "", 10},
		{"limit=5", "", 5},
		{"limit=20", "", 20},
		{"limit=500", "", 20},
		{"product_type=eGift%20Cards&limit=15", "eGift Cards", 15},
		{"product_type=Nope", "Nope", 10},
		{"product_type=%00", "�", 10},
		{"limit=0", "", 0},
		{"limit=abc", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			repo := &fakeRepository{}
			h := newTestHandler(repo)
			for _, handler := range []http.HandlerFunc{h.BestSellers, h.Popular} {
				repo.calls = 0
				rec := serve(handler, "/api/home/x?"+tt.query)

				if tt.wantLimit == 0 {
					if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"code":"invalid_parameter"`) || repo.calls != 0 {
						t.Errorf("status %d, body %s, calls %d; want 400 invalid_parameter and no call", rec.Code, rec.Body, repo.calls)
					}
					continue
				}
				if rec.Code != http.StatusOK || repo.gotType != tt.wantType || repo.gotLimit != tt.wantLimit {
					t.Errorf("status %d, got type %q limit %d, want %q %d", rec.Code, repo.gotType, repo.gotLimit, tt.wantType, tt.wantLimit)
				}
			}
		})
	}
}

func TestBannerImageURLs(t *testing.T) {
	tests := []struct {
		base, path, want string
	}{
		{"https://cdn.test", "/banners/a.jpg", "https://cdn.test/banners/a.jpg"},
		{"", "/banners/a.jpg", "/banners/a.jpg"},
		{"https://cdn.test", "https://other.test/a.jpg", "https://other.test/a.jpg"},
		{"https://cdn.test", "//other.test/a.jpg", "//other.test/a.jpg"},
	}

	for _, tt := range tests {
		t.Run(tt.base+" "+tt.path, func(t *testing.T) {
			repo := &fakeRepository{banners: []Banner{{ImageURL: tt.path, ThumbURL: tt.path, LinkURL: "/store"}}}
			got, err := NewService(repo, tt.base).Banners(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if got[0].ImageURL != tt.want || got[0].ThumbURL != tt.want || got[0].LinkURL != "/store" {
				t.Errorf("banner = %+v, want images %q and an unchanged link", got[0], tt.want)
			}
		})
	}
}
