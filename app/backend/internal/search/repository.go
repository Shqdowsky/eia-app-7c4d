package search

import (
	"context"
	"fmt"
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
