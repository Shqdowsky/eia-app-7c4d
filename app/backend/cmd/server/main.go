package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/auth"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/cart"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/catalog"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/home"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/orders"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/payment"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/config"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/database"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/logger"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/media"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/server"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/web"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/realtime"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/search"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	log := logger.New(os.Stdout, cfg.IsProduction())

	// The context is cancelled on Ctrl+C or SIGTERM (Heroku), which starts the graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database connection failed", "error", err)
		return err
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		log.Error("database migration failed", "error", err)
		return err
	}

	catalogHandler := catalog.NewHandler(catalog.NewService(catalog.NewRepository(pool)), log)
	searchHandler := search.NewHandler(search.NewService(search.NewRepository(pool)), log)
	homeHandler := home.NewHandler(home.NewService(home.NewRepository(pool), cfg.MediaBaseURL), log)
	authService := auth.NewService(auth.NewRepository(pool), cfg.JWTSecret)
	hub := realtime.NewHub()
	cartService := cart.NewService(cart.NewRepository(pool), hub)
	cartHandler := cart.NewHandler(cartService, authService, log, cfg.IsProduction())
	authHandler := auth.NewHandler(authService, log, cfg.IsProduction(), cartHandler.MergeOnSignIn)
	ordersService := orders.NewService(orders.NewRepository(pool), payment.Simulated{}, hub)
	ordersHandler := orders.NewHandler(ordersService, auth.UserID, log)
	liveHandler := realtime.NewHandler(hub, authService, log)
	if removed, err := cartService.DeleteStaleGuests(ctx); err != nil {
		log.Error("delete old guest carts", "error", err)
	} else {
		log.Info("deleted old guest carts", "count", removed)
	}

	router := server.NewRouter(server.Deps{
		Logger:   log,
		DB:       pool,
		Catalog:  catalogHandler,
		Suggest:  searchHandler,
		Home:     homeHandler,
		Auth:     authHandler,
		Cart:     cartHandler,
		Orders:   ordersHandler,
		Live:     liveHandler,
		Media:    media.Handler(),
		Frontend: web.Handler(cfg.WebDir, log),
	})
	err = server.Run(ctx, server.NewHTTPServer(cfg.Addr(), router), log)
	// The server's shutdown does not reach WebSocket connections.
	hub.Close()
	return err
}
