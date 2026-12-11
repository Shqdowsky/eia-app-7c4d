package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProductNotFound = errors.New("product not found")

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

// Product returns the product and its active, in-stock offers, cheapest first.
func (r *PostgresRepository) Product(ctx context.Context, slug string) (ProductDetail, error) {
	var out ProductDetail
	err := r.pool.QueryRow(ctx, `
		SELECT id, slug, name, description, platform, region, genre, product_type, operating_systems,
			NULLIF(cover_url, ''), to_char(release_date, 'YYYY-MM-DD')
		FROM products WHERE slug = $1`, slug,
	).Scan(&out.ID, &out.Slug, &out.Name, &out.Description, &out.Platform, &out.Region, &out.Genre,
		&out.ProductType, &out.OperatingSystems, &out.CoverURL, &out.ReleaseDate)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProductDetail{}, ErrProductNotFound
	}
	if err != nil {
		return ProductDetail{}, fmt.Errorf("query product: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT o.id, s.name, s.rating, o.price_cents, o.currency, o.stock_count
		FROM offers o
		JOIN sellers s ON s.id = o.seller_id
		WHERE o.product_id = $1 AND o.active AND o.stock_count > 0
		ORDER BY o.price_cents, s.name, o.id`, out.ID)
	if err != nil {
		return ProductDetail{}, fmt.Errorf("query offers: %w", err)
	}
	out.Offers, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ProductOffer])
	if err != nil {
		return ProductDetail{}, fmt.Errorf("read offers: %w", err)
	}
	return out, nil
}

// Filters returns the sidebar counts, scoped to q the same way GET /api/products matches it (D69).
// A blank q counts as not given.
func (r *PostgresRepository) Filters(ctx context.Context, q string) (FilterOptions, error) {
	matchSQL, matchArgs := matchClause(q)

	var options FilterOptions
	var err error

	if options.Platforms, err = r.filterValues(ctx, "p.platform", "", matchSQL, matchArgs); err != nil {
		return FilterOptions{}, err
	}
	if options.Regions, err = r.filterValues(ctx, "p.region", "", matchSQL, matchArgs); err != nil {
		return FilterOptions{}, err
	}
	if options.Genres, err = r.filterValues(ctx, "p.genre", "", matchSQL, matchArgs); err != nil {
		return FilterOptions{}, err
	}
	if options.ProductTypes, err = r.filterValues(ctx, "p.product_type", "", matchSQL, matchArgs); err != nil {
		return FilterOptions{}, err
	}
	// unnest turns each product into one row per operating system.
	options.OperatingSystems, err = r.filterValues(ctx, "os", " CROSS JOIN unnest(p.operating_systems) AS os", matchSQL, matchArgs)
	if err != nil {
		return FilterOptions{}, err
	}

	args := append(append([]any{}, matchArgs...), currencyEUR)
	sql := fmt.Sprintf("SELECT coalesce(min(o.price_from_cents), 0), coalesce(max(o.price_from_cents), 0), coalesce(min(o.currency), $%d)", len(args)) +
		listedProducts
	if matchSQL != "" {
		sql += "\nWHERE " + matchSQL
	}
	if err := r.pool.QueryRow(ctx, sql, args...).Scan(&options.Price.MinCents, &options.Price.MaxCents, &options.Price.Currency); err != nil {
		return FilterOptions{}, fmt.Errorf("query price range: %w", err)
	}
	return options, nil
}

// matchClause returns the D69 name-matching condition and its args ($1 the raw query for word
// similarity, $2 its escaped ILIKE prefix), or "", nil if q is blank.
func matchClause(q string) (string, []any) {
	if q == "" {
		return "", nil
	}
	return "(p.name ILIKE $2 OR word_similarity($1, p.name) >= 0.4)", []any{q, likePrefix(q)}
}

// filterValues puts column and join into the SQL text, so they must never come from user input.
// Products without a value (an empty genre or platform) are not counted.
func (r *PostgresRepository) filterValues(ctx context.Context, column, join, matchSQL string, matchArgs []any) ([]FilterValue, error) {
	where := column + " <> ''"
	if matchSQL != "" {
		where += " AND " + matchSQL
	}
	rows, err := r.pool.Query(ctx,
		"SELECT "+column+", count(*)"+listedProducts+join+
			" WHERE "+where+" GROUP BY "+column+" ORDER BY "+column, matchArgs...)
	if err != nil {
		return nil, fmt.Errorf("query values of %s: %w", column, err)
	}
	values, err := pgx.CollectRows(rows, pgx.RowToStructByPos[FilterValue])
	if err != nil {
		return nil, fmt.Errorf("read values of %s: %w", column, err)
	}
	return values, nil
}
