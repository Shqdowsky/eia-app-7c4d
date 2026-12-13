package orders

import (
	"context"
	"errors"
	"net/url"
	"os"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/catalog"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/payment"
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
	_, err = admin.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS pg_trgm SCHEMA public; DROP SCHEMA IF EXISTS orders_test CASCADE; CREATE SCHEMA orders_test")
	if err != nil {
		t.Fatalf("create schema: %v", err)
	}

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal("TEST_DATABASE_URL is not a URL")
	}
	q := u.Query()
	q.Set("search_path", "orders_test,public")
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

// Subtests share one schema and must run in order. The single purchase, decline and
// last-key race through the router are T6.3's.
func TestRepository(t *testing.T) {
	pool := testPool(t)
	service := NewService(NewRepository(pool), payment.Simulated{}, &fakeNotifier{})
	ctx := context.Background()

	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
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

	exec(`INSERT INTO users (id, email, password_hash) VALUES (1, 'a@example.com', 'x'), (2, 'b@example.com', 'x');
		INSERT INTO sellers (id, name, rating) VALUES (1, 'Alpha', 4.0);
		INSERT INTO products (id, slug, name, description, platform, region, genre, release_date) VALUES
			(1, 'a', 'A', 'd', 'Steam', 'Global', 'RPG', '2020-01-01'),
			(2, 'b', 'B', 'd', 'Steam', 'Global', 'RPG', '2020-01-01');
		INSERT INTO offers (id, product_id, seller_id, price_cents, stock_count) VALUES (1, 1, 1, 500, 0), (2, 2, 1, 700, 0);
		INSERT INTO license_keys (offer_id) SELECT o.id FROM offers o, generate_series(1, 3);
		INSERT INTO carts (id, user_id) VALUES (1, 1);
		INSERT INTO cart_items (cart_id, offer_id, quantity, added_at) VALUES (1, 2, 1, now() - interval '1 minute'), (1, 1, 2, now())`)
	payWithBank := Payment{Method: payment.MethodBank, ExpectedCents: 1700}
	var bought Order

	t.Run("a failed purchase changes nothing", func(t *testing.T) {
		declined := Payment{Method: payment.MethodCard, TestCard: payment.TestCardDeclined, ExpectedCents: 1700}
		if _, err := service.Checkout(ctx, 1, declined); !errors.Is(err, payment.ErrDeclined) {
			t.Fatalf("declined: %v", err)
		}
		// Another checkout holds two of the three keys of offer 1, so only one is left to take.
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx) //nolint:errcheck // only releases the locks
		if _, err := tx.Exec(ctx, "SELECT FROM license_keys WHERE offer_id = 1 LIMIT 2 FOR UPDATE"); err != nil {
			t.Fatal(err)
		}
		if _, err := service.Checkout(ctx, 1, payWithBank); !errors.Is(err, ErrCartChanged) {
			t.Fatalf("keys held elsewhere: %v", err)
		}
		if count("SELECT count(*) FROM orders") != 0 || count("SELECT count(*) FROM cart_items") != 2 ||
			count("SELECT count(*) FROM license_keys WHERE status = 'available'") != 6 || count("SELECT count(*) FROM sales") != 0 {
			t.Error("a failed checkout changed the database")
		}
	})

	t.Run("two lines, and reading them back", func(t *testing.T) {
		var err error
		bought, err = service.Checkout(ctx, 1, payWithBank)
		if err != nil {
			t.Fatal(err)
		}
		if len(bought.Items) != 2 || bought.Items[0].ProductSlug != "b" || len(bought.Items[0].Keys) != 1 ||
			len(bought.Items[1].Keys) != 2 || bought.Items[1].SellerName != "Alpha" || bought.TotalCents != 1700 {
			t.Fatalf("order = %+v", bought)
		}
		read, err := service.Order(ctx, 1, bought.ID)
		if err != nil || !reflect.DeepEqual(read, bought) {
			t.Errorf("read %+v (%v), want %+v", read, err, bought)
		}
		if count("SELECT count(*) FROM sales WHERE (product_id, quantity) IN ((1, 2), (2, 1))") != 2 ||
			count("SELECT count(*) FROM license_keys WHERE status = 'sold' AND sold_at IS NOT NULL") != 3 ||
			count("SELECT count(*) FROM cart_items") != 0 {
			t.Error("sales, keys or cart are wrong after the purchase")
		}
		if _, err := service.Checkout(ctx, 1, payWithBank); !errors.Is(err, ErrCartEmpty) {
			t.Errorf("second click: %v", err)
		}
	})

	t.Run("another user sees nothing", func(t *testing.T) {
		if _, err := service.Order(ctx, 2, bought.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("Order: %v", err)
		}
		if orders, err := service.Orders(ctx, 2); err != nil || len(orders) != 0 {
			t.Errorf("Orders = %+v, %v", orders, err)
		}
		if _, err := service.Checkout(ctx, 2, payWithBank); !errors.Is(err, ErrCartEmpty) {
			t.Errorf("Checkout without a cart: %v", err)
		}
	})

	t.Run("newest first, and reseeding keeps orders", func(t *testing.T) {
		exec("INSERT INTO cart_items (cart_id, offer_id, quantity) VALUES (1, 2, 1)")
		second, err := service.Checkout(ctx, 1, Payment{Method: payment.MethodPayPal, ExpectedCents: 700})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := catalog.Seed(ctx, pool, true); err != nil {
			t.Fatalf("Seed: %v", err)
		}
		orders, err := service.Orders(ctx, 1)
		if err != nil || len(orders) != 2 || orders[0].ID != second.ID || !reflect.DeepEqual(orders[1], bought) {
			t.Errorf("orders = %+v, %v", orders, err)
		}
	})
}
