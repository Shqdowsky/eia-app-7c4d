package catalog

import (
	"context"
	"sync"
	"testing"
)

func TestStockFollowsLicenseKeys(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	wantStock := func(step string, want int) {
		t.Helper()
		var got int
		if err := pool.QueryRow(ctx, "SELECT stock_count FROM offers WHERE id = 1").Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: stock_count = %d, want %d", step, got, want)
		}
	}

	exec(`INSERT INTO sellers (id, name, rating) VALUES (1, 'Alpha', 4.0);
		INSERT INTO products (id, slug, name, description, platform, region, genre, release_date)
			VALUES (1, 'a', 'A', 'd', 'Steam', 'Global', 'RPG', '2020-01-01');
		INSERT INTO offers (id, product_id, seller_id, price_cents, stock_count) VALUES (1, 1, 1, 500, 0)`)

	exec("INSERT INTO license_keys (offer_id) SELECT 1 FROM generate_series(1, 5)")
	wantStock("keys added", 5)
	exec("UPDATE license_keys SET status = 'sold' WHERE id = (SELECT min(id) FROM license_keys)")
	wantStock("key sold", 4)
	exec("UPDATE offers SET stock_count = 99 WHERE id = 1")
	wantStock("written by hand", 4)

	// Two sales that overlap must both be counted.
	first, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Rollback(ctx) //nolint:errcheck // does nothing after Commit
	const sell = `UPDATE license_keys SET status = 'sold'
		WHERE id = (SELECT id FROM license_keys WHERE status = 'available' ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED)`
	if _, err := first.Exec(ctx, sell); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		if _, err := pool.Exec(ctx, sell); err != nil {
			t.Error(err)
		}
	})
	// The second sale blocks on the offer's row until the first commits.
	for waiting := false; !waiting; {
		err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
			WHERE wait_event_type = 'Lock' AND datname = current_database())`).Scan(&waiting)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := first.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	wantStock("overlapping sales", 2)

	exec("DELETE FROM license_keys")
	wantStock("keys removed", 0)
}
