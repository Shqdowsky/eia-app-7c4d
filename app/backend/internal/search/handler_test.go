package search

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
	products []Product
	total    int
	suggest  []SuggestItem
	err      error
	gotQuery string
	called   bool
}

func (f *fakeRepository) Search(_ context.Context, p Params) ([]Product, int, error) {
	f.gotQuery = p.Query
	f.called = true
	return f.products, f.total, f.err
}

func (f *fakeRepository) Suggest(_ context.Context, query string) ([]SuggestItem, error) {
	f.gotQuery = query
	f.called = true
	return f.suggest, f.err
}

func newTestHandler(repo Repository) *Handler {
	return NewHandler(NewService(repo), slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func serve(handler http.HandlerFunc, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestSearch(t *testing.T) {
	t.Run("200 with the list shape", func(t *testing.T) {
		repo := &fakeRepository{
			products: []Product{{ID: 12, Slug: "a-steam", Name: "A", Platform: "Steam", Region: "Global", Genre: "RPG",
				ReleaseDate: "2015-05-19", PriceFromCents: 599, Currency: "EUR", OffersCount: 4}},
			total: 1,
		}
		rec := serve(newTestHandler(repo).Search, "/api/search?q=%20witcher%20")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
		}
		if repo.gotQuery != "witcher" {
			t.Errorf("query reached the repository as %q, want it trimmed", repo.gotQuery)
		}
		want := `{"items":[{"id":12,"slug":"a-steam","name":"A","platform":"Steam","region":"Global","genre":"RPG","cover_url":null,"release_date":"2015-05-19","price_from_cents":599,"currency":"EUR","offers_count":4}],"page":1,"page_size":24,"total":1}`
		if got := strings.TrimSpace(rec.Body.String()); got != want {
			t.Errorf("body = %s\nwant %s", got, want)
		}
	})

	t.Run("no matches", func(t *testing.T) {
		rec := serve(newTestHandler(&fakeRepository{}).Search, "/api/search?q=nope")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
		}
		want := `{"items":[],"page":1,"page_size":24,"total":0}`
		if got := strings.TrimSpace(rec.Body.String()); got != want {
			t.Errorf("body = %s\nwant %s", got, want)
		}
	})

	t.Run("invalid parameters", func(t *testing.T) {
		tests := []struct {
			query     string
			parameter string
		}{
			{"q=", "q"},
			{"q=%20%20", "q"},
			{"q=" + strings.Repeat("a", 101), "q"},
			{"q=ok&page=0", "page"},
			{"q=ok&page=x", "page"},
			{"q=ok&page_size=0", "page_size"},
		}
		for _, tt := range tests {
			t.Run(tt.query, func(t *testing.T) {
				repo := &fakeRepository{}
				rec := serve(newTestHandler(repo).Search, "/api/search?"+tt.query)

				body := rec.Body.String()
				if rec.Code != http.StatusBadRequest {
					t.Errorf("status = %d, want 400, body %s", rec.Code, body)
				}
				if !strings.Contains(body, `"code":"invalid_parameter"`) || !strings.Contains(body, tt.parameter) {
					t.Errorf("body = %s, want invalid_parameter naming %s", body, tt.parameter)
				}
				if repo.called {
					t.Error("repository was called for an invalid request")
				}
			})
		}
	})

	t.Run("a valid q at exactly 100 characters is accepted", func(t *testing.T) {
		rec := serve(newTestHandler(&fakeRepository{}).Search, "/api/search?q="+strings.Repeat("a", 100))
		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want 200, body %s", rec.Code, rec.Body)
		}
	})

	t.Run("page size is clamped", func(t *testing.T) {
		repo := &fakeRepository{}
		rec := serve(newTestHandler(repo).Search, "/api/search?q=a&page_size=500")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
		}
		want := `"page_size":60`
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("body = %s, want it to contain %s", rec.Body, want)
		}
	})

	t.Run("500 on repository error", func(t *testing.T) {
		rec := serve(newTestHandler(&fakeRepository{err: errors.New("secret detail")}).Search, "/api/search?q=a")

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("body leaked the internal error: %s", rec.Body)
		}
	})
}

func TestSuggest(t *testing.T) {
	t.Run("200 with at most 5 items", func(t *testing.T) {
		repo := &fakeRepository{suggest: []SuggestItem{
			{ID: 12, Slug: "a-steam", Name: "A", Platform: "Steam", PriceFromCents: 599, Currency: "EUR"},
		}}
		rec := serve(newTestHandler(repo).Suggest, "/api/search/suggest?q=%20wtch%20")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
		}
		if repo.gotQuery != "wtch" {
			t.Errorf("query reached the repository as %q, want it trimmed", repo.gotQuery)
		}
		want := `{"items":[{"id":12,"slug":"a-steam","name":"A","platform":"Steam","price_from_cents":599,"currency":"EUR"}]}`
		if got := strings.TrimSpace(rec.Body.String()); got != want {
			t.Errorf("body = %s\nwant %s", got, want)
		}
	})

	t.Run("short query returns an empty list without calling the repository", func(t *testing.T) {
		for _, query := range []string{"", "a", "%20", "%20a%20"} {
			repo := &fakeRepository{suggest: []SuggestItem{{ID: 1}}}
			rec := serve(newTestHandler(repo).Suggest, "/api/search/suggest?q="+query)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != `{"items":[]}` {
				t.Errorf("q=%q body = %s, want an empty list", query, got)
			}
			if repo.called {
				t.Errorf("q=%q: repository was called for a too-short query", query)
			}
		}
	})

	t.Run("missing q returns an empty list", func(t *testing.T) {
		rec := serve(newTestHandler(&fakeRepository{}).Suggest, "/api/search/suggest")
		if got := strings.TrimSpace(rec.Body.String()); got != `{"items":[]}` {
			t.Errorf("body = %s, want an empty list", got)
		}
	})

	t.Run("500 on repository error", func(t *testing.T) {
		rec := serve(newTestHandler(&fakeRepository{err: errors.New("secret detail")}).Suggest, "/api/search/suggest?q=abc")

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("body leaked the internal error: %s", rec.Body)
		}
	})
}
