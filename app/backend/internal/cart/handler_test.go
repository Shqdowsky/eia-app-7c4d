package cart

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/constants"
)

type fakeRepo struct {
	items []Item
	line  Line // what the limit rules see
	err   error

	calls   int
	owner   Owner
	written int // the quantity the rules allowed
}

func (f *fakeRepo) Items(_ context.Context, owner Owner) ([]Item, error) {
	f.calls++
	f.owner = owner
	return f.items, f.err
}

func (f *fakeRepo) SetQuantity(_ context.Context, owner Owner, _ int64, rule func(Line) (int, error)) error {
	f.calls++
	f.owner = owner
	if f.err != nil {
		return f.err
	}
	quantity, err := rule(f.line)
	f.written = quantity
	return err
}

func (f *fakeRepo) Remove(_ context.Context, owner Owner, _ int64) error {
	f.calls++
	f.owner = owner
	return f.err
}

func (f *fakeRepo) Merge(_ context.Context, userID int64, tokenHash []byte) error {
	f.calls++
	f.owner = Owner{UserID: userID, TokenHash: tokenHash}
	return f.err
}

func (f *fakeRepo) DeleteStaleGuests(context.Context, time.Time) (int64, error) {
	return 0, f.err
}

type fakeTokens struct{}

func (fakeTokens) ParseToken(token string) (int64, error) {
	if token != "valid" {
		return 0, errors.New("bad token")
	}
	return 7, nil
}

func newTestHandler(repo *fakeRepo, production bool) *Handler {
	return NewHandler(NewService(repo, &fakeNotifier{}), fakeTokens{}, slog.New(slog.NewTextHandler(io.Discard, nil)), production)
}

var (
	guestCookie = &http.Cookie{Name: constants.CartCookieName, Value: "guest-token"}
	userCookie  = &http.Cookie{Name: constants.AuthCookieName, Value: "valid"}
)

// send runs a request through the cart routes. Headers replace the JSON content type default.
func send(h *Handler, method, path, body string, headers map[string]string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Get("/api/cart", h.Get)
	r.Post("/api/cart/items", h.Add)
	r.Patch("/api/cart/items/{offer_id}", h.SetQuantity)
	r.Delete("/api/cart/items/{offer_id}", h.Remove)

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestRejectedRequests(t *testing.T) {
	foreign := map[string]string{"Origin": "http://evil.test"}
	text := map[string]string{"Content-Type": "text/plain"}
	tests := []struct {
		name, method, path, body string
		headers                  map[string]string
		status                   int
		code                     string
	}{
		{"add, foreign origin", "POST", "/api/cart/items", `{"offer_id":1}`, foreign, 403, "bad_origin"},
		{"set, foreign origin", "PATCH", "/api/cart/items/1", `{"quantity":1}`, foreign, 403, "bad_origin"},
		{"remove, foreign origin", "DELETE", "/api/cart/items/1", "", foreign, 403, "bad_origin"},
		{"add, not JSON", "POST", "/api/cart/items", `{"offer_id":1}`, text, 415, "unsupported_media_type"},
		{"set, not JSON", "PATCH", "/api/cart/items/1", `{"quantity":1}`, text, 415, "unsupported_media_type"},
		{"add, broken JSON", "POST", "/api/cart/items", `{`, nil, 400, "invalid_parameter"},
		{"add, no offer id", "POST", "/api/cart/items", `{}`, nil, 400, "invalid_parameter"},
		{"add, offer id as text", "POST", "/api/cart/items", `{"offer_id":"1"}`, nil, 400, "invalid_parameter"},
		{"add, body too large", "POST", "/api/cart/items", `{"offer_id":1,"x":"` + strings.Repeat("a", 4<<10) + `"}`, nil, 400, "invalid_parameter"},
		{"set, zero quantity", "PATCH", "/api/cart/items/1", `{"quantity":0}`, nil, 400, "invalid_parameter"},
		{"set, fraction", "PATCH", "/api/cart/items/1", `{"quantity":1.5}`, nil, 400, "invalid_parameter"},
		{"set, bad offer id", "PATCH", "/api/cart/items/abc", `{"quantity":1}`, nil, 400, "invalid_parameter"},
		{"remove, zero offer id", "DELETE", "/api/cart/items/0", "", nil, 400, "invalid_parameter"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			rec := send(newTestHandler(repo, false), tt.method, tt.path, tt.body, tt.headers, guestCookie)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), `"code":"`+tt.code+`"`) {
				t.Errorf("status = %d, body %s; want %d %s", rec.Code, rec.Body, tt.status, tt.code)
			}
			if repo.calls != 0 {
				t.Error("the repository was called")
			}
		})
	}
}

func TestLimits(t *testing.T) {
	stocked := func(stock, quantity, lines int) Line {
		return Line{OfferExists: true, Active: true, Stock: stock, Quantity: quantity, Lines: lines}
	}
	inactive := Line{OfferExists: true, Stock: 5, Quantity: 1, Lines: 1}
	tests := []struct {
		name    string
		line    Line
		set     int // 0 adds one, otherwise sets this quantity
		status  int
		code    string
		written int
	}{
		{"new line", stocked(5, 0, 0), 0, 200, "", 1},
		{"one more", stocked(5, 4, 1), 0, 200, "", 5},
		{"unknown offer", Line{}, 0, 404, "not_found", 0},
		{"inactive", inactive, 0, 409, "out_of_stock", 0},
		{"sold out", stocked(0, 0, 0), 0, 409, "out_of_stock", 0},
		{"over the stock", stocked(3, 3, 1), 0, 409, "quantity_limit", 0},
		{"over ten", stocked(50, 10, 1), 0, 409, "quantity_limit", 0},
		{"twentieth line", stocked(5, 0, 19), 0, 200, "", 1},
		{"twenty-first line", stocked(5, 0, 20), 0, 409, "cart_full", 0},
		{"full cart, existing line", stocked(5, 1, 21), 0, 200, "", 2},
		{"set to ten", stocked(50, 1, 1), 10, 200, "", 10},
		{"set to eleven", stocked(50, 1, 1), 11, 409, "quantity_limit", 0},
		{"set over the stock", stocked(3, 1, 1), 4, 409, "quantity_limit", 0},
		{"lower after the stock fell", stocked(3, 8, 1), 2, 200, "", 2},
		{"set inactive", inactive, 2, 409, "out_of_stock", 0},
		{"set a missing line", stocked(5, 0, 1), 2, 404, "not_found", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{line: tt.line}
			method, path, body := "POST", "/api/cart/items", `{"offer_id":1}`
			if tt.set > 0 {
				method, path, body = "PATCH", "/api/cart/items/1", fmt.Sprintf(`{"quantity":%d}`, tt.set)
			}
			rec := send(newTestHandler(repo, false), method, path, body, nil, guestCookie)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, body %s; want %d", rec.Code, rec.Body, tt.status)
			}
			if tt.code != "" && !strings.Contains(rec.Body.String(), `"code":"`+tt.code+`"`) {
				t.Errorf("body = %s, want code %s", rec.Body, tt.code)
			}
			if repo.written != tt.written {
				t.Errorf("written = %d, want %d", repo.written, tt.written)
			}
			if tt.status != 200 && len(rec.Result().Cookies()) != 0 {
				t.Error("a failed change set a cookie")
			}
		})
	}
}

func TestSetWithoutCart(t *testing.T) {
	repo := &fakeRepo{}
	rec := send(newTestHandler(repo, false), "PATCH", "/api/cart/items/1", `{"quantity":2}`, nil)
	if rec.Code != 404 || repo.calls != 0 {
		t.Errorf("status = %d, repository calls = %d", rec.Code, repo.calls)
	}
}

func TestNewGuestCookie(t *testing.T) {
	line := Line{OfferExists: true, Active: true, Stock: 5}
	for name, production := range map[string]bool{"development": false, "production": true} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeRepo{line: line}
			rec := send(newTestHandler(repo, production), "POST", "/api/cart/items", `{"offer_id":1}`, nil)

			cookies := rec.Result().Cookies()
			if len(cookies) != 1 {
				t.Fatalf("got %d cookies, body %s", len(cookies), rec.Body)
			}
			c := cookies[0]
			if c.Name != constants.CartCookieName || !c.HttpOnly || c.Secure != production ||
				c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 30*24*60*60 {
				t.Errorf("wrong cookie attributes: %+v", c)
			}
			if raw, err := base64.RawURLEncoding.DecodeString(c.Value); err != nil || len(raw) != 32 {
				t.Error("the cookie does not hold 32 random bytes")
			}
			if !bytes.Equal(repo.owner.TokenHash, hashToken(c.Value)) {
				t.Error("the repository did not get the hash of the cookie")
			}
		})
	}
}

func TestOwnerAndCookieRenewal(t *testing.T) {
	expired := &http.Cookie{Name: constants.AuthCookieName, Value: "expired"}
	user := Owner{UserID: 7}
	guest := Owner{TokenHash: hashToken(guestCookie.Value)}
	tests := []struct {
		name, method, path, body string
		cookies                  []*http.Cookie
		owner                    Owner
		renewed                  bool
	}{
		{"guest reads", "GET", "/api/cart", "", []*http.Cookie{guestCookie}, guest, false},
		{"guest adds", "POST", "/api/cart/items", `{"offer_id":1}`, []*http.Cookie{guestCookie}, guest, true},
		{"guest removes", "DELETE", "/api/cart/items/1", "", []*http.Cookie{guestCookie}, guest, true},
		{"account adds", "POST", "/api/cart/items", `{"offer_id":1}`, []*http.Cookie{userCookie, guestCookie}, user, false},
		{"bad sign-in is a guest", "GET", "/api/cart", "", []*http.Cookie{expired, guestCookie}, guest, false},
		{"nobody", "GET", "/api/cart", "", nil, Owner{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{line: Line{OfferExists: true, Active: true, Stock: 5}}
			rec := send(newTestHandler(repo, false), tt.method, tt.path, tt.body, nil, tt.cookies...)
			if rec.Code != 200 {
				t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
			}
			if repo.owner.UserID != tt.owner.UserID || !bytes.Equal(repo.owner.TokenHash, tt.owner.TokenHash) {
				t.Errorf("owner = %+v, want %+v", repo.owner, tt.owner)
			}
			cookies := rec.Result().Cookies()
			if renewed := len(cookies) == 1 && cookies[0].Value == guestCookie.Value; renewed != tt.renewed {
				t.Errorf("cookie renewed = %v, want %v", renewed, tt.renewed)
			}
		})
	}
}

func TestAvailabilityAndTotals(t *testing.T) {
	item := func(id int64, price, quantity int, active bool, stock int) Item {
		return Item{OfferID: id, PriceCents: price, Currency: "EUR", Quantity: quantity, Active: active, Stock: stock}
	}
	repo := &fakeRepo{items: []Item{
		item(1, 599, 2, true, 50),
		item(2, 1000, 3, true, 3),
		item(3, 700, 3, true, 2),
		item(4, 800, 1, false, 9),
		item(5, 900, 1, true, 0),
	}}
	cart, err := NewService(repo, &fakeNotifier{}).Get(context.Background(), Owner{UserID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if cart.Count != 5 || cart.TotalCents != 2*599+3*1000 || cart.Currency != "EUR" {
		t.Errorf("count = %d, total = %d, currency = %q", cart.Count, cart.TotalCents, cart.Currency)
	}
	want := []struct {
		max, total int
		available  bool
	}{{10, 1198, true}, {3, 3000, true}, {2, 2100, false}, {0, 800, false}, {0, 900, false}}
	for i, w := range want {
		got := cart.Items[i]
		if got.MaxQuantity != w.max || got.LineTotalCents != w.total || got.Available != w.available {
			t.Errorf("item %d: max %d, total %d, available %v; want %+v", got.OfferID, got.MaxQuantity, got.LineTotalCents, got.Available, w)
		}
	}
}

func TestEmptyCartJSON(t *testing.T) {
	rec := send(newTestHandler(&fakeRepo{}, false), "GET", "/api/cart", "", nil)
	want := `{"items":[],"count":0,"total_cents":0,"currency":"EUR"}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

func TestRepositoryErrorIsHidden(t *testing.T) {
	rec := send(newTestHandler(&fakeRepo{err: errors.New("secret detail")}, false), "GET", "/api/cart", "", nil)
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "secret detail") {
		t.Errorf("status = %d, body %s", rec.Code, rec.Body)
	}
}

func TestMergeOnSignIn(t *testing.T) {
	tests := []struct {
		name    string
		cookie  *http.Cookie
		err     error
		calls   int
		cleared bool
	}{
		{"merged", guestCookie, nil, 1, true},
		{"failed merge keeps the cookie", guestCookie, errors.New("down"), 1, false},
		{"no guest cart", nil, nil, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{err: tt.err}
			req := httptest.NewRequest("POST", "/api/auth/login", nil)
			if tt.cookie != nil {
				req.AddCookie(tt.cookie)
			}
			rec := httptest.NewRecorder()
			newTestHandler(repo, false).MergeOnSignIn(rec, req, 7)

			if repo.calls != tt.calls {
				t.Errorf("repository calls = %d, want %d", repo.calls, tt.calls)
			}
			if tt.calls > 0 && (repo.owner.UserID != 7 || !bytes.Equal(repo.owner.TokenHash, hashToken(guestCookie.Value))) {
				t.Errorf("merged %+v", repo.owner)
			}
			cookies := rec.Result().Cookies()
			if cleared := len(cookies) == 1 && cookies[0].Value == "" && cookies[0].MaxAge < 0; cleared != tt.cleared {
				t.Errorf("cookie cleared = %v, want %v", cleared, tt.cleared)
			}
		})
	}
}

type fakeNotifier struct{ sent []string }

func (f *fakeNotifier) Notify(userID int64, event string) {
	f.sent = append(f.sent, fmt.Sprintf("%d %s", userID, event))
}

func TestNotifications(t *testing.T) {
	ctx := context.Background()
	user, guest := Owner{UserID: 7}, Owner{TokenHash: []byte("hash")}
	inCart := Line{OfferExists: true, Active: true, Stock: 5, Quantity: 1, Lines: 1}
	tests := []struct {
		name string
		repo *fakeRepo
		do   func(*Service)
		want []string
	}{
		{"add", &fakeRepo{line: inCart}, func(s *Service) { s.Add(ctx, user, 1) }, []string{"7 cart.invalidated"}},
		{"set quantity", &fakeRepo{line: inCart}, func(s *Service) { s.SetQuantity(ctx, user, 1, 2) }, []string{"7 cart.invalidated"}},
		{"remove", &fakeRepo{}, func(s *Service) { s.Remove(ctx, user, 1) }, []string{"7 cart.invalidated"}},
		{"merge at sign-in", &fakeRepo{}, func(s *Service) { s.Merge(ctx, 7, "token") }, []string{"7 cart.invalidated"}},
		{"guest", &fakeRepo{line: inCart}, func(s *Service) { s.Add(ctx, guest, 1) }, nil},
		{"refused change", &fakeRepo{}, func(s *Service) { s.Add(ctx, user, 1) }, nil},
		{"failed write", &fakeRepo{err: errors.New("down")}, func(s *Service) { s.Remove(ctx, user, 1) }, nil},
		{"failed merge", &fakeRepo{err: errors.New("down")}, func(s *Service) { s.Merge(ctx, 7, "token") }, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notifier := &fakeNotifier{}
			tt.do(NewService(tt.repo, notifier))
			if !slices.Equal(notifier.sent, tt.want) {
				t.Errorf("sent %v, want %v", notifier.sent, tt.want)
			}
		})
	}
}
