package orders

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/payment"
)

type fakeRepo struct {
	lines  []Line
	orders []Order
	err    error

	calls  int
	userID int64
	bought []Line
}

// Checkout runs the two callbacks the way the real transaction does.
func (f *fakeRepo) Checkout(_ context.Context, userID int64, method string,
	approve func([]Line) ([]Line, int, error), pay func(int) error) (Order, error) {
	f.calls++
	f.userID = userID
	if f.err != nil {
		return Order{}, f.err
	}
	lines, total, err := approve(f.lines)
	if err != nil {
		return Order{}, err
	}
	if err := pay(total); err != nil {
		return Order{}, err
	}
	f.bought = lines
	return Order{ID: 1, Method: method, TotalCents: total, Currency: currencyEUR}, nil
}

func (f *fakeRepo) Orders(_ context.Context, userID int64) ([]Order, error) {
	f.userID = userID
	return f.orders, f.err
}

func (f *fakeRepo) Order(_ context.Context, userID, _ int64) (Order, error) {
	f.userID = userID
	if f.err != nil {
		return Order{}, f.err
	}
	return f.orders[0], nil
}

type fakeNotifier struct{ sent []string }

func (f *fakeNotifier) Notify(userID int64, event string) {
	f.sent = append(f.sent, fmt.Sprintf("%d %s", userID, event))
}

func line(offerID int64, price, quantity int, active bool, stock int) Line {
	return Line{Item: Item{PriceCents: price, Quantity: quantity}, OfferID: offerID, Active: active, Stock: stock}
}

// Two lines can be bought (1000 in total), the other two cannot.
var lines = []Line{
	line(1, 300, 2, true, 2),
	line(2, 400, 1, true, 9),
	line(3, 500, 3, true, 2),
	line(4, 600, 1, false, 9),
}

const validBody = `{"method":"card","test_card":"success","expected_total_cents":1000}`

func send(repo *fakeRepo, notifier *fakeNotifier, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	signedIn := func(context.Context) (int64, bool) { return 7, true }
	h := NewHandler(NewService(repo, payment.Simulated{}, notifier), signedIn, slog.New(slog.NewTextHandler(io.Discard, nil)))
	r := chi.NewRouter()
	r.Post("/api/checkout", h.Checkout)
	r.Get("/api/orders", h.List)
	r.Get("/api/orders/{id}", h.Get)

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestCheckout(t *testing.T) {
	tests := []struct {
		name, body string
		lines      []Line
		status     int
		code       string
	}{
		{"card", validBody, lines, 201, ""},
		{"paypal needs no test card", `{"method":"paypal","expected_total_cents":1000}`, lines, 201, ""},
		{"bank ignores the test card", `{"method":"bank","test_card":"declined","expected_total_cents":1000}`, lines, 201, ""},
		{"declined card", `{"method":"card","test_card":"declined","expected_total_cents":1000}`, lines, 402, "payment_declined"},
		{"another total", `{"method":"bank","expected_total_cents":999}`, lines, 409, "cart_changed"},
		{"no lines", `{"method":"bank","expected_total_cents":0}`, nil, 409, "cart_empty"},
		{"no available line", `{"method":"bank","expected_total_cents":0}`, lines[2:], 409, "cart_empty"},
		{"broken JSON", `{`, lines, 400, "invalid_parameter"},
		{"unknown method", `{"method":"cash","expected_total_cents":1000}`, lines, 400, "invalid_parameter"},
		{"card without a test card", `{"method":"card","expected_total_cents":1000}`, lines, 400, "invalid_parameter"},
		{"unknown test card", `{"method":"card","test_card":"4242","expected_total_cents":1000}`, lines, 400, "invalid_parameter"},
		{"no total", `{"method":"bank"}`, lines, 400, "invalid_parameter"},
		{"negative total", `{"method":"bank","expected_total_cents":-1}`, lines, 400, "invalid_parameter"},
		{"fraction", `{"method":"bank","expected_total_cents":10.5}`, lines, 400, "invalid_parameter"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, notifier := &fakeRepo{lines: tt.lines}, &fakeNotifier{}
			rec := send(repo, notifier, "POST", "/api/checkout", tt.body, nil)
			if rec.Code != tt.status || (tt.code != "" && !strings.Contains(rec.Body.String(), `"code":"`+tt.code+`"`)) {
				t.Fatalf("status = %d, body %s; want %d %s", rec.Code, rec.Body, tt.status, tt.code)
			}
			var want []string
			if tt.status == 201 {
				want = []string{"7 cart.invalidated", "7 orders.invalidated"}
				if repo.userID != 7 || len(repo.bought) != 2 || rec.Header().Get("Cache-Control") != "no-store" {
					t.Errorf("user %d bought %+v", repo.userID, repo.bought)
				}
			}
			if !slices.Equal(notifier.sent, want) {
				t.Errorf("sent %v, want %v", notifier.sent, want)
			}
			if tt.status == 400 && repo.calls != 0 {
				t.Error("an invalid request reached the repository")
			}
		})
	}
}

func TestCheckoutRejectsOtherPages(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		status  int
	}{
		{"foreign origin", map[string]string{"Origin": "http://evil.test"}, 403},
		{"not JSON", map[string]string{"Content-Type": "text/plain"}, 415},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{lines: lines}
			rec := send(repo, &fakeNotifier{}, "POST", "/api/checkout", validBody, tt.headers)
			if rec.Code != tt.status || repo.calls != 0 {
				t.Errorf("status = %d, repository calls = %d", rec.Code, repo.calls)
			}
		})
	}
}

func TestReadOrders(t *testing.T) {
	order := Order{ID: 7, CreatedAt: time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC), Method: "card", TotalCents: 1198, Currency: "EUR",
		Items: []Item{{ProductSlug: "a", Name: "A", Platform: "Steam", Region: "Global", SellerName: "S", PriceCents: 599, Quantity: 2, Keys: []string{"K1", "K2"}}}}
	const orderJSON = `{"id":7,"created_at":"2026-12-13T12:00:00Z","method":"card","total_cents":1198,"currency":"EUR",` +
		`"items":[{"product_slug":"a","name":"A","platform":"Steam","region":"Global","cover_url":null,"seller_name":"S","price_cents":599,"quantity":2,"keys":["K1","K2"]}]}`

	tests := []struct {
		name, path string
		repo       *fakeRepo
		status     int
		want       string
	}{
		{"list", "/api/orders", &fakeRepo{orders: []Order{order}}, 200, `{"items":[` + orderJSON + `]}`},
		{"empty list", "/api/orders", &fakeRepo{}, 200, `{"items":[]}`},
		{"one", "/api/orders/7", &fakeRepo{orders: []Order{order}}, 200, orderJSON},
		{"unknown", "/api/orders/8", &fakeRepo{err: ErrNotFound}, 404, `"code":"not_found"`},
		{"id is not a number", "/api/orders/abc", &fakeRepo{}, 404, `"code":"not_found"`},
		{"database error is not shown", "/api/orders", &fakeRepo{err: errors.New("secret detail")}, 500, `"code":"internal_error"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(tt.repo, &fakeNotifier{}, "GET", tt.path, "", nil)
			body := strings.TrimSpace(rec.Body.String())
			if rec.Code != tt.status || !strings.Contains(body, tt.want) || strings.Contains(body, "secret detail") {
				t.Errorf("status = %d, body %s; want %d %s", rec.Code, body, tt.status, tt.want)
			}
		})
	}
}
