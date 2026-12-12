package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/auth"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/catalog"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/home"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/config"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/database"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/logger"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/media"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/server"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/web"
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
	authHandler := auth.NewHandler(auth.NewService(auth.NewRepository(pool), cfg.JWTSecret), log, cfg.IsProduction())
	router := server.NewRouter(log, pool, catalogHandler, searchHandler, homeHandler, authHandler, media.Handler(), web.Handler(cfg.WebDir, log))
	return server.Run(ctx, server.NewHTTPServer(cfg.Addr(), router), log)
}
