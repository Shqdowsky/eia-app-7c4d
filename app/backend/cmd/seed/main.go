// Command seed fills the database with generated catalog data.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/catalog"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/config"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/database"
)

func main() {
	reset := flag.Bool("reset", false, "delete the existing catalog before seeding")
	flag.Parse()

	if err := run(*reset); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run(reset bool) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}

	counts, err := catalog.Seed(ctx, pool, reset)
	if errors.Is(err, catalog.ErrAlreadySeeded) {
		return errors.New("products already exist, nothing was changed (use -reset to replace them)")
	}
	if err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	fmt.Printf("created %d products, %d sellers, %d offers, %d sales, %d banners\n",
		counts.Products, counts.Sellers, counts.Offers, counts.Sales, counts.Banners)
	return nil
}
