package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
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

// Deps is everything the router serves.
type Deps struct {
	Logger   *slog.Logger
	DB       health.Pinger
	Catalog  Catalog
	Suggest  Suggest
	Home     Home
	Auth     Auth
	Cart     Cart
	Orders   Orders
	Live     http.Handler
	Media    http.Handler
	Frontend http.Handler
}

// NewRouter wires the routes.
// Anything that is not a known route goes to the frontend, except /api/*, which gets a JSON 404.
func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(httpx.Recover(d.Logger), httpx.RequestLogger(d.Logger))

	r.Get("/healthz", health.Handler(d.DB))
	r.Route("/api", d.apiRoutes)

	r.Method(http.MethodGet, "/ws", d.Live)
	r.Method(http.MethodGet, "/banners/*", d.Media)
	r.Method(http.MethodHead, "/banners/*", d.Media)

	r.NotFound(d.Frontend.ServeHTTP)
	r.MethodNotAllowed(httpx.MethodNotAllowed)

	return r
}

func (d Deps) apiRoutes(r chi.Router) {
	r.NotFound(httpx.NotFound) // unknown API paths never reach the frontend

	r.Get("/products", d.Catalog.ListProducts)
	r.Get("/products/{slug}", d.Catalog.Product)
	r.Get("/filters", d.Catalog.Filters)
	r.Get("/search/suggest", d.Suggest.Suggest)

	r.Route("/home", func(r chi.Router) {
		r.Get("/banners", d.Home.Banners)
		r.Get("/categories", d.Home.Categories)
		r.Get("/best-sellers", d.Home.BestSellers)
		r.Get("/popular", d.Home.Popular)
		r.Get("/genres", d.Home.Genres)
	})

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", d.Auth.Register)
		r.Post("/login", d.Auth.Login)
		r.Post("/logout", d.Auth.Logout)
	})

	r.Get("/cart", d.Cart.Get)
	r.Post("/cart/items", d.Cart.Add)
	r.Patch("/cart/items/{offer_id}", d.Cart.SetQuantity)
	r.Delete("/cart/items/{offer_id}", d.Cart.Remove)

	r.Group(func(r chi.Router) {
		r.Use(d.Auth.RequireAuth)

		r.Get("/me", d.Auth.Me)
		r.Post("/checkout", d.Orders.Checkout)
		r.Get("/orders", d.Orders.List)
		r.Get("/orders/{id}", d.Orders.Get)
	})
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
