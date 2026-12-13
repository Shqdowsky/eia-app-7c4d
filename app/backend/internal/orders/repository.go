package orders

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Checkout(ctx context.Context, userID int64, method string,
	approve func([]Line) ([]Line, int, error), pay func(totalCents int) error) (Order, error) {
	var order Order
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		lines, cartID, err := lockCartLines(ctx, tx, userID)
		if err != nil {
			return err
		}
		lines, total, err := approve(lines)
		if err != nil {
			return err
		}

		// Always in offer_id order: selling a key locks its offer (stock trigger), and two
		// checkouts locking offers in different orders would deadlock.
		byOffer := make([]*Line, len(lines))
		for i := range lines {
			byOffer[i] = &lines[i]
		}
		slices.SortFunc(byOffer, func(a, b *Line) int { return cmp.Compare(a.OfferID, b.OfferID) })

		keyIDs := make([][]int64, len(byOffer))
		for i, line := range byOffer {
			keyIDs[i], line.Keys, err = takeKeys(ctx, tx, line.OfferID, line.Quantity)
			if err != nil {
				return err
			}
		}

		if err := pay(total); err != nil {
			return err
		}

		for i, line := range byOffer {
			_, err := tx.Exec(ctx, "UPDATE license_keys SET status = 'sold', sold_at = now() WHERE id = ANY($1)", keyIDs[i])
			if err != nil {
				return fmt.Errorf("mark keys sold: %w", err)
			}
			_, err = tx.Exec(ctx, "DELETE FROM cart_items WHERE cart_id = $1 AND offer_id = $2", cartID, line.OfferID)
			if err != nil {
				return fmt.Errorf("remove cart line: %w", err)
			}
		}

		order, err = insertOrder(ctx, tx, userID, method, total, lines)
		return err
	})
	if err != nil {
		return Order{}, err
	}
	return order, nil
}

// lockCartLines locks the cart and its lines until the transaction ends, so a second checkout
// or a cart change waits. A user without a cart has no lines.
func lockCartLines(ctx context.Context, tx pgx.Tx, userID int64) ([]Line, int64, error) {
	var cartID int64
	err := tx.QueryRow(ctx, "SELECT id FROM carts WHERE user_id = $1 FOR UPDATE", userID).Scan(&cartID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, fmt.Errorf("lock cart: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT o.id, p.id, p.slug, p.name, p.platform, p.region, NULLIF(p.cover_url, ''), s.name,
			o.price_cents, i.quantity, o.active, o.stock_count
		FROM cart_items i
		JOIN offers o ON o.id = i.offer_id
		JOIN products p ON p.id = o.product_id
		JOIN sellers s ON s.id = o.seller_id
		WHERE i.cart_id = $1
		ORDER BY i.added_at, o.id
		FOR UPDATE OF i`, cartID)
	if err != nil {
		return nil, 0, fmt.Errorf("query cart lines: %w", err)
	}
	lines, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (l Line, err error) {
		err = row.Scan(&l.OfferID, &l.ProductID, &l.ProductSlug, &l.Name, &l.Platform, &l.Region,
			&l.CoverURL, &l.SellerName, &l.PriceCents, &l.Quantity, &l.Active, &l.Stock)
		return l, err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("read cart lines: %w", err)
	}
	return lines, cartID, nil
}

// takeKeys locks quantity available keys of the offer, skipping those another checkout holds.
func takeKeys(ctx context.Context, tx pgx.Tx, offerID int64, quantity int) (ids []int64, keys []string, err error) {
	rows, err := tx.Query(ctx, `
		SELECT id, key_value FROM license_keys
		WHERE offer_id = $1 AND status = 'available'
		ORDER BY id LIMIT $2
		FOR UPDATE SKIP LOCKED`, offerID, quantity)
	if err != nil {
		return nil, nil, fmt.Errorf("query keys: %w", err)
	}
	var id int64
	var key string
	_, err = pgx.ForEachRow(rows, []any{&id, &key}, func() error {
		ids = append(ids, id)
		keys = append(keys, key)
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("read keys: %w", err)
	}
	if len(keys) < quantity {
		return nil, nil, ErrCartChanged
	}
	return ids, keys, nil
}

// insertOrder writes the order, its items and a sales row per line.
func insertOrder(ctx context.Context, tx pgx.Tx, userID int64, method string, total int, lines []Line) (Order, error) {
	order := Order{Method: method, TotalCents: total, Currency: currencyEUR}
	err := tx.QueryRow(ctx, `
		INSERT INTO orders (user_id, method, total_cents, currency) VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`, userID, method, total, order.Currency).Scan(&order.ID, &order.CreatedAt)
	if err != nil {
		return Order{}, fmt.Errorf("insert order: %w", err)
	}
	order.CreatedAt = order.CreatedAt.UTC()

	for _, line := range lines {
		_, err := tx.Exec(ctx, `
			INSERT INTO order_items (order_id, product_slug, name, platform, region, cover_url,
				seller_name, price_cents, quantity, keys)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			order.ID, line.ProductSlug, line.Name, line.Platform, line.Region, line.CoverURL,
			line.SellerName, line.PriceCents, line.Quantity, line.Keys)
		if err != nil {
			return Order{}, fmt.Errorf("insert order item: %w", err)
		}
		_, err = tx.Exec(ctx, "INSERT INTO sales (product_id, quantity) VALUES ($1, $2)", line.ProductID, line.Quantity)
		if err != nil {
			return Order{}, fmt.Errorf("insert sale: %w", err)
		}
		order.Items = append(order.Items, line.Item)
	}
	return order, nil
}

func (r *PostgresRepository) Orders(ctx context.Context, userID int64) ([]Order, error) {
	return r.query(ctx, userID, nil)
}

// Order returns ErrNotFound for another user's order, the same as for an unknown id.
func (r *PostgresRepository) Order(ctx context.Context, userID, orderID int64) (Order, error) {
	orders, err := r.query(ctx, userID, &orderID)
	if err != nil {
		return Order{}, err
	}
	if len(orders) == 0 {
		return Order{}, ErrNotFound
	}
	return orders[0], nil
}

// query reads the user's orders, or only the one named by orderID, newest first.
func (r *PostgresRepository) query(ctx context.Context, userID int64, orderID *int64) ([]Order, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT o.id, o.created_at, o.method, o.total_cents, o.currency,
			i.product_slug, i.name, i.platform, i.region, i.cover_url, i.seller_name,
			i.price_cents, i.quantity, i.keys
		FROM orders o
		JOIN order_items i ON i.order_id = o.id
		WHERE o.user_id = $1 AND ($2::bigint IS NULL OR o.id = $2)
		ORDER BY o.created_at DESC, o.id DESC, i.id`, userID, orderID)
	if err != nil {
		return nil, fmt.Errorf("query orders: %w", err)
	}

	var orders []Order
	var o Order
	var i Item
	_, err = pgx.ForEachRow(rows, []any{&o.ID, &o.CreatedAt, &o.Method, &o.TotalCents, &o.Currency,
		&i.ProductSlug, &i.Name, &i.Platform, &i.Region, &i.CoverURL, &i.SellerName,
		&i.PriceCents, &i.Quantity, &i.Keys}, func() error {
		if len(orders) == 0 || orders[len(orders)-1].ID != o.ID {
			order := o
			order.CreatedAt = o.CreatedAt.UTC()
			orders = append(orders, order)
		}
		last := &orders[len(orders)-1]
		last.Items = append(last.Items, i)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read orders: %w", err)
	}
	return orders, nil
}
