package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

type fakeCatalog struct{}

func (fakeCatalog) ListProducts(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("products"))
}

func (fakeCatalog) Product(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("product"))
}

func (fakeCatalog) Filters(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("filters"))
}

type fakeSearch struct{}

func (fakeSearch) Suggest(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("suggest"))
}

type fakeHome struct{}

func (fakeHome) Banners(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("banners"))
}

func (fakeHome) Categories(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("categories"))
}

func (fakeHome) BestSellers(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("best-sellers"))
}

func (fakeHome) Popular(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("popular"))
}

func (fakeHome) Genres(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("genres"))
}

type fakeAuth struct{}

func (fakeAuth) Register(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("register"))
}

func (fakeAuth) Login(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("login"))
}

func (fakeAuth) Logout(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("logout"))
}

func (fakeAuth) Me(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("me"))
}

func (fakeAuth) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Protected", "yes")
		next.ServeHTTP(w, r)
	})
}

type fakeCart struct{}

func (fakeCart) Get(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("cart"))
}

func (fakeCart) Add(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("cart add"))
}

func (fakeCart) SetQuantity(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("cart set"))
}

func (fakeCart) Remove(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("cart remove"))
}

type fakeOrders struct{}

func (fakeOrders) Checkout(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("checkout"))
}

func (fakeOrders) List(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("orders"))
}

func (fakeOrders) Get(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("order"))
}

var live = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("live"))
})

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

var media = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("media"))
})

func TestRouter(t *testing.T) {
	frontend := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("frontend"))
	})
	healthy := NewRouter(Deps{
		Logger:   discard,
		DB:       fakePinger{},
		Catalog:  fakeCatalog{},
		Suggest:  fakeSearch{},
		Home:     fakeHome{},
		Auth:     fakeAuth{},
		Cart:     fakeCart{},
		Orders:   fakeOrders{},
		Live:     live,
		Media:    media,
		Frontend: frontend,
	})
	broken := NewRouter(Deps{
		Logger:   discard,
		DB:       fakePinger{err: errors.New("down")},
		Catalog:  fakeCatalog{},
		Suggest:  fakeSearch{},
		Home:     fakeHome{},
		Auth:     fakeAuth{},
		Cart:     fakeCart{},
		Orders:   fakeOrders{},
		Live:     live,
		Media:    media,
		Frontend: frontend,
	})

	tests := []struct {
		name       string
		router     http.Handler
		method     string
		target     string
		wantStatus int
		wantBody   string
	}{
		{"healthy", healthy, http.MethodGet, "/healthz", 200, `{"status":"ok","db":"ok"}`},
		{"database down", broken, http.MethodGet, "/healthz", 503, `{"status":"error","db":"error"}`},
		{"products", healthy, http.MethodGet, "/api/products", 200, "products"},
		{"product", healthy, http.MethodGet, "/api/products/some-slug", 200, "product"},
		{"filters", healthy, http.MethodGet, "/api/filters", 200, "filters"},
		{"checkout", healthy, http.MethodPost, "/api/checkout", 200, "checkout"},
		{"orders", healthy, http.MethodGet, "/api/orders", 200, "orders"},
		{"order", healthy, http.MethodGet, "/api/orders/7", 200, "order"},
		{"websocket", healthy, http.MethodGet, "/ws", 200, "live"},
		{"unknown search list path is a JSON 404", healthy, http.MethodGet, "/api/search", 404, `"code":"not_found"`},
		{"search suggest", healthy, http.MethodGet, "/api/search/suggest?q=a", 200, "suggest"},
		{"banners", healthy, http.MethodGet, "/api/home/banners", 200, "banners"},
		{"categories", healthy, http.MethodGet, "/api/home/categories", 200, "categories"},
		{"best sellers", healthy, http.MethodGet, "/api/home/best-sellers", 200, "best-sellers"},
		{"popular", healthy, http.MethodGet, "/api/home/popular", 200, "popular"},
		{"genres", healthy, http.MethodGet, "/api/home/genres", 200, "genres"},
		{"register", healthy, http.MethodPost, "/api/auth/register", 200, "register"},
		{"login", healthy, http.MethodPost, "/api/auth/login", 200, "login"},
		{"logout", healthy, http.MethodPost, "/api/auth/logout", 200, "logout"},
		{"me", healthy, http.MethodGet, "/api/me", 200, "me"},
		{"wrong method on login", healthy, http.MethodGet, "/api/auth/login", 405, `"code":"method_not_allowed"`},
		{"cart", healthy, http.MethodGet, "/api/cart", 200, "cart"},
		{"cart add", healthy, http.MethodPost, "/api/cart/items", 200, "cart add"},
		{"cart set", healthy, http.MethodPatch, "/api/cart/items/1", 200, "cart set"},
		{"cart remove", healthy, http.MethodDelete, "/api/cart/items/1", 200, "cart remove"},
		{"banner image", healthy, http.MethodGet, "/banners/a.jpg", 200, "media"},
		{"banner image head", healthy, http.MethodHead, "/banners/a.jpg", 200, "media"},
		{"wrong method on banner image", healthy, http.MethodPost, "/banners/a.jpg", 405, `"code":"method_not_allowed"`},
		{"wrong method on products", healthy, http.MethodPost, "/api/products", 405, `"code":"method_not_allowed"`},
		{"unknown api path", healthy, http.MethodGet, "/api/x", 404, `"code":"not_found"`},
		{"api root", healthy, http.MethodGet, "/api", 404, `"code":"not_found"`},
		{"wrong method", healthy, http.MethodPost, "/healthz", 405, `"code":"method_not_allowed"`},
		{"other paths go to the frontend", healthy, http.MethodGet, "/store", 200, "frontend"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tt.router.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.target, nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}

func TestProtectedRoutes(t *testing.T) {
	router := NewRouter(Deps{
		Logger:   discard,
		DB:       fakePinger{},
		Catalog:  fakeCatalog{},
		Suggest:  fakeSearch{},
		Home:     fakeHome{},
		Auth:     fakeAuth{},
		Cart:     fakeCart{},
		Orders:   fakeOrders{},
		Live:     live,
		Media:    media,
		Frontend: http.NotFoundHandler(),
	})
	tests := []struct{ method, target, want string }{
		{http.MethodGet, "/api/me", "yes"},
		{http.MethodPost, "/api/checkout", "yes"},
		{http.MethodGet, "/api/orders", "yes"},
		{http.MethodGet, "/api/orders/7", "yes"},
		{http.MethodGet, "/api/products", ""},
		{http.MethodGet, "/api/cart", ""},
		{http.MethodPost, "/api/auth/login", ""},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.target, nil))
		if got := rec.Header().Get("X-Protected"); got != tt.want {
			t.Errorf("%s %s: protected = %q, want %q", tt.method, tt.target, got, tt.want)
		}
	}
}

func TestRouterPanicReturnsJSON500(t *testing.T) {
	frontend := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	router := NewRouter(Deps{
		Logger:   discard,
		DB:       fakePinger{},
		Catalog:  fakeCatalog{},
		Suggest:  fakeSearch{},
		Home:     fakeHome{},
		Auth:     fakeAuth{},
		Cart:     fakeCart{},
		Orders:   fakeOrders{},
		Live:     live,
		Media:    media,
		Frontend: frontend,
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/anything", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"code":"internal_error"`) || strings.Contains(rec.Body.String(), "boom") {
		t.Errorf("unexpected body: %q", rec.Body.String())
	}
}

func TestRunStopsOnContextCancel(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	listener.Close()

	srv := NewHTTPServer(addr, http.NotFoundHandler())
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, srv, discard) }()

	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run returned %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}
