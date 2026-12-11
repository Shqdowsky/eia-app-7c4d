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
	suggest  []SuggestItem
	err      error
	gotQuery string
	called   bool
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
