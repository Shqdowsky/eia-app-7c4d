package home

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// listedProducts is the "listed in the store" rule (D37), the same join as in catalog and search.
const listedProducts = `
FROM products p
JOIN (
	SELECT product_id, min(price_cents) AS price_from_cents, min(currency) AS currency, count(*) AS offers_count
	FROM offers
	WHERE active AND stock_count > 0
	GROUP BY product_id
) o ON o.product_id = p.id`

const productColumns = `
SELECT p.id, p.slug, p.name, p.platform, p.region, p.genre, NULLIF(p.cover_url, ''),
	to_char(p.release_date, 'YYYY-MM-DD'), o.price_from_cents, o.currency, o.offers_count`

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Banners(ctx context.Context) ([]Banner, error) {
	return collect[Banner](ctx, r.pool, "banners", `
		SELECT id, title, image_url, thumb_url, link_url
		FROM banners WHERE active ORDER BY position, id`)
}

func (r *PostgresRepository) CategoryValues(ctx context.Context) ([]CategoryValue, error) {
	return collect[CategoryValue](ctx, r.pool, "category values",
		"SELECT 'type', p.product_type"+listedProducts+
			" UNION SELECT 'platform', p.platform"+listedProducts)
}

// BestSellers returns the products with the most sold units; an empty productType means all.
func (r *PostgresRepository) BestSellers(ctx context.Context, productType string, limit int) ([]Product, error) {
	return collect[Product](ctx, r.pool, "best sellers", productColumns+listedProducts+`
		LEFT JOIN (SELECT product_id, sum(quantity) AS sold FROM sales GROUP BY product_id) s ON s.product_id = p.id
		WHERE $1 = '' OR p.product_type = $1
		ORDER BY coalesce(s.sold, 0) DESC, p.popularity DESC, p.id
		LIMIT $2`, productType, limit)
}

func (r *PostgresRepository) Popular(ctx context.Context, productType string, limit int) ([]Product, error) {
	return collect[Product](ctx, r.pool, "popular products", productColumns+listedProducts+`
		WHERE $1 = '' OR p.product_type = $1
		ORDER BY p.popularity DESC, p.id
		LIMIT $2`, productType, limit)
}

func (r *PostgresRepository) Genres(ctx context.Context) ([]Genre, error) {
	return collect[Genre](ctx, r.pool, "genres",
		"SELECT p.genre, count(*)"+listedProducts+
			" WHERE p.genre <> '' GROUP BY p.genre ORDER BY count(*) DESC, p.genre")
}

// collect reads all rows into T, matching columns to fields by position.
func collect[T any](ctx context.Context, pool *pgxpool.Pool, what, sql string, args ...any) ([]T, error) {
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query %s: %w", what, err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[T])
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", what, err)
	}
	return items, nil
}
