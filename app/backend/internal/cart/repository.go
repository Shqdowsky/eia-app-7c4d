package cart

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ownerFilter matches the cart of an Owner: the unset half (user 0 or a NULL hash) matches nothing.
const ownerFilter = "(c.user_id = $1 OR c.token_hash = $2)"

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// Items returns the lines with the current data of their offers, in the order they were added.
func (r *PostgresRepository) Items(ctx context.Context, owner Owner) ([]Item, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT o.id, p.slug, p.name, p.platform, p.region, NULLIF(p.cover_url, ''), s.name,
			o.price_cents, o.currency, i.quantity, o.active, o.stock_count
		FROM carts c
		JOIN cart_items i ON i.cart_id = c.id
		JOIN offers o ON o.id = i.offer_id
		JOIN products p ON p.id = o.product_id
		JOIN sellers s ON s.id = o.seller_id
		WHERE `+ownerFilter+`
		ORDER BY i.added_at, o.id`, owner.UserID, owner.TokenHash)
	if err != nil {
		return nil, fmt.Errorf("query cart items: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
	if err != nil {
		return nil, fmt.Errorf("read cart items: %w", err)
	}
	return items, nil
}

// SetQuantity writes the quantity that rule returns for one offer, creating the cart if needed.
// Everything runs in one transaction, so an error from rule leaves nothing behind.
func (r *PostgresRepository) SetQuantity(ctx context.Context, owner Owner, offerID int64, rule func(Line) (int, error)) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		cartID, err := lockCart(ctx, tx, owner)
		if err != nil {
			return err
		}

		var line Line
		err = tx.QueryRow(ctx, "SELECT active, stock_count FROM offers WHERE id = $1", offerID).
			Scan(&line.Active, &line.Stock)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("query offer: %w", err)
		}
		line.OfferExists = err == nil

		err = tx.QueryRow(ctx, `
			SELECT count(*), COALESCE(sum(quantity) FILTER (WHERE offer_id = $2), 0)
			FROM cart_items WHERE cart_id = $1`, cartID, offerID).Scan(&line.Lines, &line.Quantity)
		if err != nil {
			return fmt.Errorf("query cart line: %w", err)
		}

		quantity, err := rule(line)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO cart_items (cart_id, offer_id, quantity) VALUES ($1, $2, $3)
			ON CONFLICT (cart_id, offer_id) DO UPDATE SET quantity = EXCLUDED.quantity`,
			cartID, offerID, quantity)
		if err != nil {
			return fmt.Errorf("write cart line: %w", err)
		}
		return nil
	})
}

// lockCart creates or touches the owner's cart. The row stays locked until the transaction
// ends, so two writes to one cart run one after the other and cannot both pass a limit.
func lockCart(ctx context.Context, tx pgx.Tx, owner Owner) (int64, error) {
	column, value := "token_hash", any(owner.TokenHash)
	if owner.UserID != 0 {
		column, value = "user_id", owner.UserID
	}
	var id int64
	err := tx.QueryRow(ctx, "INSERT INTO carts ("+column+") VALUES ($1) ON CONFLICT ("+column+
		") DO UPDATE SET updated_at = now() RETURNING id", value).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("lock cart: %w", err)
	}
	return id, nil
}

// Remove deletes a line. A line that is not there changes nothing.
// The cart is locked before the line, as in checkout, so the two cannot deadlock.
func (r *PostgresRepository) Remove(ctx context.Context, owner Owner, offerID int64) error {
	_, err := r.pool.Exec(ctx, `
		WITH cart AS (
			UPDATE carts c SET updated_at = now() WHERE `+ownerFilter+`
			RETURNING c.id
		)
		DELETE FROM cart_items WHERE offer_id = $3 AND cart_id IN (SELECT id FROM cart)`,
		owner.UserID, owner.TokenHash, offerID)
	if err != nil {
		return fmt.Errorf("remove cart line: %w", err)
	}
	return nil
}

// Merge moves the lines of a guest cart into the account's cart and deletes the guest cart.
// Where both have an offer, the higher quantity wins.
func (r *PostgresRepository) Merge(ctx context.Context, userID int64, tokenHash []byte) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var guestID int64
		err := tx.QueryRow(ctx, "SELECT id FROM carts WHERE token_hash = $1 FOR UPDATE", tokenHash).Scan(&guestID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("query guest cart: %w", err)
		}

		cartID, err := lockCart(ctx, tx, Owner{UserID: userID})
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO cart_items (cart_id, offer_id, quantity, added_at)
			SELECT $1, offer_id, quantity, added_at FROM cart_items WHERE cart_id = $2
			ON CONFLICT (cart_id, offer_id)
			DO UPDATE SET quantity = GREATEST(cart_items.quantity, EXCLUDED.quantity)`, cartID, guestID)
		if err != nil {
			return fmt.Errorf("merge cart lines: %w", err)
		}
		if _, err := tx.Exec(ctx, "DELETE FROM carts WHERE id = $1", guestID); err != nil {
			return fmt.Errorf("delete guest cart: %w", err)
		}
		return nil
	})
}

// DeleteStaleGuests removes the guest carts not changed since before and returns how many.
func (r *PostgresRepository) DeleteStaleGuests(ctx context.Context, before time.Time) (int64, error) {
	tag, err := r.pool.Exec(ctx, "DELETE FROM carts WHERE user_id IS NULL AND updated_at < $1", before)
	if err != nil {
		return 0, fmt.Errorf("delete guest carts: %w", err)
	}
	return tag.RowsAffected(), nil
}
