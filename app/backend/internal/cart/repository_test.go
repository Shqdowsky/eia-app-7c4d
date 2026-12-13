package cart

import (
	"context"
	"errors"
	"net/url"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/catalog"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/database"
)

// testPool returns a pool on a new, empty, migrated schema of the test database.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	raw := os.Getenv("TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping database integration test")
	}
	ctx := context.Background()

	admin, err := database.Connect(ctx, raw)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(admin.Close)
	// pg_trgm goes into public, so dropping the test schema does not drop it.
	_, err = admin.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS pg_trgm SCHEMA public; DROP SCHEMA IF EXISTS cart_test CASCADE; CREATE SCHEMA cart_test")
	if err != nil {
		t.Fatalf("create schema: %v", err)
	}

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is not a URL")
	}
	q := u.Query()
	q.Set("search_path", "cart_test,public")
	u.RawQuery = q.Encode()

	pool, err := database.Connect(ctx, u.String())
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return pool
}

// Subtests share one schema and must run in order.
func TestRepository(t *testing.T) {
	pool := testPool(t)
	service := NewService(NewRepository(pool), &fakeNotifier{})
	ctx := context.Background()

	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	count := func(sql string) (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	if _, err := catalog.Seed(ctx, pool, false); err != nil {
		t.Fatalf("Seed: %v", err)
	}
	exec("INSERT INTO users (id, email, password_hash) VALUES (1, 'a@example.com', 'x')")
	var offers []int64
	rows, err := pool.Query(ctx, "SELECT id FROM offers ORDER BY id LIMIT 21")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		offers = append(offers, id)
	}
	exec("UPDATE offers SET stock_count = 50, active = true WHERE id = ANY($1)", offers)

	guest := Owner{TokenHash: hashToken("guest")}

	t.Run("parallel adds cannot pass the limit", func(t *testing.T) {
		var wg sync.WaitGroup
		errs := make(chan error, 15)
		for range 15 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, err := service.Add(ctx, guest, offers[0])
				errs <- err
			}()
		}
		wg.Wait()
		close(errs)

		refused := 0
		for err := range errs {
			if errors.Is(err, ErrQuantityLimit) {
				refused++
			} else if err != nil {
				t.Fatal(err)
			}
		}
		cart, err := service.Get(ctx, guest)
		if err != nil {
			t.Fatal(err)
		}
		if refused != 5 || cart.Count != 10 || len(cart.Items) != 1 || cart.Items[0].SellerName == "" {
			t.Errorf("refused = %d, cart = %+v", refused, cart)
		}
	})

	t.Run("a refused add leaves no cart", func(t *testing.T) {
		_, err := service.Add(ctx, Owner{TokenHash: hashToken("other")}, -1)
		if !errors.Is(err, ErrOfferNotFound) || count("SELECT count(*) FROM carts") != 1 {
			t.Errorf("err = %v, carts = %d", err, count("SELECT count(*) FROM carts"))
		}
	})

	t.Run("merge gives the cart to an account without one, in order", func(t *testing.T) {
		if _, err := service.Add(ctx, guest, offers[1]); err != nil {
			t.Fatal(err)
		}
		if err := service.Merge(ctx, 1, "guest"); err != nil {
			t.Fatal(err)
		}
		cart, err := service.Get(ctx, Owner{UserID: 1})
		if err != nil {
			t.Fatal(err)
		}
		if len(cart.Items) != 2 || cart.Items[0].OfferID != offers[0] || cart.Items[0].Quantity != 10 || cart.Items[1].OfferID != offers[1] {
			t.Errorf("cart = %+v", cart)
		}
		if count("SELECT count(*) FROM carts WHERE token_hash IS NOT NULL") != 0 {
			t.Error("the guest cart is still there")
		}
		if err := service.Merge(ctx, 1, "guest"); err != nil {
			t.Errorf("merging a gone cart: %v", err)
		}
	})

	t.Run("merge keeps more than twenty lines", func(t *testing.T) {
		for _, id := range offers[2:] {
			if _, err := service.Add(ctx, guest, id); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := service.Add(ctx, guest, offers[0]); err != nil {
			t.Fatal(err)
		}
		if err := service.Merge(ctx, 1, "guest"); err != nil {
			t.Fatal(err)
		}
		cart, err := service.Get(ctx, Owner{UserID: 1})
		if err != nil {
			t.Fatal(err)
		}
		// The account's 10 of the first offer beats the guest's 1.
		if len(cart.Items) != 21 || cart.Items[0].Quantity != 10 {
			t.Errorf("lines = %d, first quantity = %d", len(cart.Items), cart.Items[0].Quantity)
		}
	})

	t.Run("remove", func(t *testing.T) {
		exec("UPDATE carts SET updated_at = now() - interval '1 day'")
		if _, err := service.Remove(ctx, guest, offers[0]); err != nil {
			t.Fatal(err)
		}
		if count("SELECT count(*) FROM cart_items") != 21 {
			t.Error("another owner's line was removed")
		}
		cart, err := service.Remove(ctx, Owner{UserID: 1}, offers[0])
		if err != nil {
			t.Fatal(err)
		}
		if len(cart.Items) != 20 || count("SELECT count(*) FROM carts WHERE updated_at > now() - interval '1 hour'") != 1 {
			t.Errorf("lines = %d, or updated_at did not change", len(cart.Items))
		}
	})

	t.Run("cleanup deletes only old guest carts", func(t *testing.T) {
		for _, token := range []string{"old", "recent"} {
			if _, err := service.Add(ctx, Owner{TokenHash: hashToken(token)}, offers[0]); err != nil {
				t.Fatal(err)
			}
		}
		exec("UPDATE carts SET updated_at = now() - interval '31 days' WHERE user_id IS NOT NULL OR token_hash = $1", hashToken("old"))
		removed, err := service.DeleteStaleGuests(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if removed != 1 || count("SELECT count(*) FROM carts") != 2 {
			t.Errorf("removed = %d, carts left = %d", removed, count("SELECT count(*) FROM carts"))
		}
	})

	t.Run("seeding again works with a filled cart", func(t *testing.T) {
		if _, err := catalog.Seed(ctx, pool, true); err != nil {
			t.Fatalf("Seed with reset: %v", err)
		}
		if n := count("SELECT count(*) FROM cart_items"); n != 0 {
			t.Errorf("lines left = %d", n)
		}
	})
}
