package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/orders"
)

const buyOne = `{"method":"card","test_card":"success","expected_total_cents":500}`

// shopState is everything a checkout may change: keys, stock, cart lines and orders.
func shopState(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var state string
	err := pool.QueryRow(t.Context(), `SELECT concat_ws(' | ',
		(SELECT string_agg(id || ':' || status, ',' ORDER BY id) FROM license_keys),
		(SELECT string_agg(id || ':' || stock_count, ',' ORDER BY id) FROM offers),
		(SELECT string_agg(offer_id || 'x' || quantity, ',' ORDER BY offer_id) FROM cart_items),
		(SELECT count(*) FROM orders))`).Scan(&state)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func TestCheckoutPurchase(t *testing.T) {
	api, pool := cartAPI(t)
	buyer := register(t, api)
	readCart(t, api(http.MethodPost, "/api/cart/items", `{"offer_id":1}`, buyer))
	readCart(t, api(http.MethodPost, "/api/cart/items", `{"offer_id":1}`, buyer))

	rec := api(http.MethodPost, "/api/checkout", `{"method":"card","test_card":"success","expected_total_cents":1000}`, buyer)
	if rec.Code != http.StatusCreated {
		t.Fatalf("checkout: status = %d, body %s", rec.Code, rec.Body)
	}
	var order orders.Order
	if err := json.Unmarshal(rec.Body.Bytes(), &order); err != nil {
		t.Fatal(err)
	}
	if len(order.Items) != 1 || len(order.Items[0].Keys) != 2 || order.Items[0].Keys[0] == order.Items[0].Keys[1] {
		t.Fatalf("want one item with two different keys, got %d items", len(order.Items))
	}

	var stock int
	if err := pool.QueryRow(t.Context(), "SELECT stock_count FROM offers WHERE id = 1").Scan(&stock); err != nil {
		t.Fatal(err)
	}
	if stock != 1 {
		t.Errorf("stock = %d, want 1", stock)
	}
	if got := readCart(t, api(http.MethodGet, "/api/cart", "", buyer)); len(got.Items) != 0 {
		t.Errorf("cart still has %d lines", len(got.Items))
	}

	list := api(http.MethodGet, "/api/orders", "", buyer)
	var body struct{ Items []orders.Order }
	if err := json.Unmarshal(list.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if list.Code != http.StatusOK || len(body.Items) != 1 || body.Items[0].ID != order.ID {
		t.Errorf("orders: status = %d, %d orders", list.Code, len(body.Items))
	}
}

func TestCheckoutDeclinedCard(t *testing.T) {
	api, pool := cartAPI(t)
	buyer := register(t, api)
	readCart(t, api(http.MethodPost, "/api/cart/items", `{"offer_id":1}`, buyer))
	before := shopState(t, pool)

	rec := api(http.MethodPost, "/api/checkout", `{"method":"card","test_card":"declined","expected_total_cents":500}`, buyer)
	if rec.Code != http.StatusPaymentRequired || !strings.Contains(rec.Body.String(), `"code":"payment_declined"`) {
		t.Errorf("checkout: status = %d, body %s", rec.Code, rec.Body)
	}
	if after := shopState(t, pool); after != before {
		t.Errorf("state changed:\n%s\n%s", before, after)
	}
}

func TestCheckoutLastKey(t *testing.T) {
	api, pool := cartAPI(t)
	if _, err := pool.Exec(t.Context(), "DELETE FROM license_keys WHERE offer_id = 1 AND id > 1"); err != nil {
		t.Fatal(err)
	}
	second := api(http.MethodPost, "/api/auth/register", `{"email":"second@example.com","password":"correct-password"}`, nil)
	buyers := []*http.Cookie{register(t, api), authCookie(t, second)}
	for _, buyer := range buyers {
		readCart(t, api(http.MethodPost, "/api/cart/items", `{"offer_id":1}`, buyer))
	}

	start := make(chan struct{})
	results := make([]*httptest.ResponseRecorder, len(buyers))
	var wg sync.WaitGroup
	for i, buyer := range buyers {
		wg.Go(func() {
			<-start
			results[i] = api(http.MethodPost, "/api/checkout", buyOne, buyer)
		})
	}
	close(start)
	wg.Wait()

	codes := []int{results[0].Code, results[1].Code}
	slices.Sort(codes)
	if !slices.Equal(codes, []int{http.StatusCreated, http.StatusConflict}) {
		t.Errorf("statuses = %v, want 201 and 409", codes)
	}
	var made int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM orders").Scan(&made); err != nil {
		t.Fatal(err)
	}
	if made != 1 {
		t.Errorf("orders = %d, want 1", made)
	}
}
