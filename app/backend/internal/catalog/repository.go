package catalog

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// Products returns one page of products and the number of matches on all pages.
func (r *PostgresRepository) Products(ctx context.Context, p Params) ([]Product, int, error) {
	page, count := buildQuery(p)

	var total int
	if err := r.pool.QueryRow(ctx, count.sql, count.args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	rows, err := r.pool.Query(ctx, page.sql, page.args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query products: %w", err)
	}
	products, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Product])
	if err != nil {
		return nil, 0, fmt.Errorf("read products: %w", err)
	}
	return products, total, nil
}

func (r *PostgresRepository) Filters(ctx context.Context) (FilterOptions, error) {
	var options FilterOptions
	var err error

	if options.Platforms, err = r.filterValues(ctx, "p.platform", ""); err != nil {
		return FilterOptions{}, err
	}
	if options.Regions, err = r.filterValues(ctx, "p.region", ""); err != nil {
		return FilterOptions{}, err
	}
	if options.Genres, err = r.filterValues(ctx, "p.genre", ""); err != nil {
		return FilterOptions{}, err
	}
	if options.ProductTypes, err = r.filterValues(ctx, "p.product_type", ""); err != nil {
		return FilterOptions{}, err
	}
	// unnest turns each product into one row per operating system.
	options.OperatingSystems, err = r.filterValues(ctx, "os", " CROSS JOIN unnest(p.operating_systems) AS os")
	if err != nil {
		return FilterOptions{}, err
	}

	err = r.pool.QueryRow(ctx,
		"SELECT coalesce(min(o.price_from_cents), 0), coalesce(max(o.price_from_cents), 0), coalesce(min(o.currency), $1)"+listedProducts,
		currencyEUR,
	).Scan(&options.Price.MinCents, &options.Price.MaxCents, &options.Price.Currency)
	if err != nil {
		return FilterOptions{}, fmt.Errorf("query price range: %w", err)
	}
	return options, nil
}

// filterValues puts column and join into the SQL text, so they must never come from user input.
// Products without a value (an empty genre or platform) are not counted.
func (r *PostgresRepository) filterValues(ctx context.Context, column, join string) ([]FilterValue, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT "+column+", count(*)"+listedProducts+join+
			" WHERE "+column+" <> '' GROUP BY "+column+" ORDER BY "+column)
	if err != nil {
		return nil, fmt.Errorf("query values of %s: %w", column, err)
	}
	values, err := pgx.CollectRows(rows, pgx.RowToStructByPos[FilterValue])
	if err != nil {
		return nil, fmt.Errorf("read values of %s: %w", column, err)
	}
	return values, nil
}
