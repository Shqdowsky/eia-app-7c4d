package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/health"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

const shutdownTimeout = 10 * time.Second

type Catalog interface {
	ListProducts(w http.ResponseWriter, r *http.Request)
	Product(w http.ResponseWriter, r *http.Request)
	Filters(w http.ResponseWriter, r *http.Request)
}

// Suggest is the header search's autocomplete dropdown; the product list search is now
// GET /api/products' own q parameter (D74), so this interface no longer needs a Search method.
type Suggest interface {
	Suggest(w http.ResponseWriter, r *http.Request)
}

// Home has one handler per homepage block.
type Home interface {
	Banners(w http.ResponseWriter, r *http.Request)
	Categories(w http.ResponseWriter, r *http.Request)
	BestSellers(w http.ResponseWriter, r *http.Request)
	Popular(w http.ResponseWriter, r *http.Request)
	Genres(w http.ResponseWriter, r *http.Request)
}

// Auth has the account endpoints and the middleware that protects signed-in routes.
type Auth interface {
	Register(w http.ResponseWriter, r *http.Request)
	Login(w http.ResponseWriter, r *http.Request)
	Logout(w http.ResponseWriter, r *http.Request)
	Me(w http.ResponseWriter, r *http.Request)
	RequireAuth(next http.Handler) http.Handler
}

type Cart interface {
	Get(w http.ResponseWriter, r *http.Request)
	Add(w http.ResponseWriter, r *http.Request)
	SetQuantity(w http.ResponseWriter, r *http.Request)
	Remove(w http.ResponseWriter, r *http.Request)
}

// Orders has the checkout and the order history. All of it needs a signed-in user.
type Orders interface {
	Checkout(w http.ResponseWriter, r *http.Request)
	List(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
}

// NewRouter wires the routes.
// Anything that is not a known route goes to the frontend, except /api/*, which gets a JSON 404.
func NewRouter(logger *slog.Logger, db health.Pinger, catalog Catalog, suggest Suggest, home Home, auth Auth, cart Cart, orders Orders, live, media, frontend http.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(httpx.Recover(logger))
	r.Use(httpx.RequestLogger(logger))

	r.Get("/healthz", health.Handler(db))
	r.Get("/api/products", catalog.ListProducts)
	r.Get("/api/products/{slug}", catalog.Product)
	r.Get("/api/filters", catalog.Filters)
	r.Get("/api/search/suggest", suggest.Suggest)
	r.Get("/api/home/banners", home.Banners)
	r.Get("/api/home/categories", home.Categories)
	r.Get("/api/home/best-sellers", home.BestSellers)
	r.Get("/api/home/popular", home.Popular)
	r.Get("/api/home/genres", home.Genres)
	r.Post("/api/auth/register", auth.Register)
	r.Post("/api/auth/login", auth.Login)
	r.Post("/api/auth/logout", auth.Logout)
	r.With(auth.RequireAuth).Get("/api/me", auth.Me)
	r.Get("/api/cart", cart.Get)
	r.Post("/api/cart/items", cart.Add)
	r.Patch("/api/cart/items/{offer_id}", cart.SetQuantity)
	r.Delete("/api/cart/items/{offer_id}", cart.Remove)
	r.With(auth.RequireAuth).Post("/api/checkout", orders.Checkout)
	r.With(auth.RequireAuth).Get("/api/orders", orders.List)
	r.With(auth.RequireAuth).Get("/api/orders/{id}", orders.Get)
	r.Method(http.MethodGet, "/ws", live)
	r.Method(http.MethodGet, "/banners/*", media)
	r.Method(http.MethodHead, "/banners/*", media)

	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/api" || strings.HasPrefix(req.URL.Path, "/api/") {
			httpx.NotFound(w, req)
			return
		}
		frontend.ServeHTTP(w, req)
	})
	r.MethodNotAllowed(httpx.MethodNotAllowed)

	return r
}

func NewHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

// Run starts the server and blocks until ctx is cancelled (SIGINT or SIGTERM),
// then lets in-flight requests finish before returning.
func Run(ctx context.Context, srv *http.Server, logger *slog.Logger) error {
	errCh := make(chan error, 1)
	go func() {
		logger.Info("server listening", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		logger.Info("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	return nil
}
