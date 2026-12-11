package search

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// listedProducts mirrors catalog's "listed in the store" rule: an active offer in stock.
const listedProducts = `
FROM products p
JOIN (
	SELECT product_id, min(price_cents) AS price_from_cents, min(currency) AS currency, count(*) AS offers_count
	FROM offers
	WHERE active AND stock_count > 0
	GROUP BY product_id
) o ON o.product_id = p.id`

// $1 is the raw query (for word similarity), $2 its escaped ILIKE prefix pattern (D69).
const matchCondition = `(p.name ILIKE $2 OR word_similarity($1, p.name) >= 0.4)`
const rankOrder = `(p.name ILIKE $2) DESC, word_similarity($1, p.name) DESC, p.popularity DESC, p.id`

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// Search returns one page of matches and the number of matches on all pages.
func (r *PostgresRepository) Search(ctx context.Context, p Params) ([]Product, int, error) {
	prefix := likePrefix(p.Query)

	var total int
	err := r.pool.QueryRow(ctx, "SELECT count(*)"+listedProducts+"\nWHERE "+matchCondition, p.Query, prefix).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count search results: %w", err)
	}

	// The cast keeps a very large page number from overflowing the offset.
	offset := int64(min(p.Page-1, math.MaxInt32)) * int64(p.PageSize)
	rows, err := r.pool.Query(ctx, `SELECT p.id, p.slug, p.name, p.platform, p.region, p.genre, NULLIF(p.cover_url, ''),
		to_char(p.release_date, 'YYYY-MM-DD'), o.price_from_cents, o.currency, o.offers_count`+
		listedProducts+"\nWHERE "+matchCondition+"\nORDER BY "+rankOrder+"\nLIMIT $3 OFFSET $4",
		p.Query, prefix, p.PageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query search results: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Product])
	if err != nil {
		return nil, 0, fmt.Errorf("read search results: %w", err)
	}
	return items, total, nil
}

func (r *PostgresRepository) Suggest(ctx context.Context, query string) ([]SuggestItem, error) {
	prefix := likePrefix(query)
	rows, err := r.pool.Query(ctx, `SELECT p.id, p.slug, p.name, p.platform, o.price_from_cents, o.currency`+
		listedProducts+"\nWHERE "+matchCondition+"\nORDER BY "+rankOrder+"\nLIMIT 5",
		query, prefix)
	if err != nil {
		return nil, fmt.Errorf("query suggestions: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[SuggestItem])
	if err != nil {
		return nil, fmt.Errorf("read suggestions: %w", err)
	}
	return items, nil
}

// likePrefix escapes %, _ and \ so they match literally, then adds the wildcard suffix for "starts with".
func likePrefix(q string) string {
	q = strings.ReplaceAll(q, `\`, `\\`)
	q = strings.ReplaceAll(q, "%", `\%`)
	q = strings.ReplaceAll(q, "_", `\_`)
	return q + "%"
}
