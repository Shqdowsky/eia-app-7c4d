package auth

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testSecret = "test-only-secret-of-at-least-32-bytes"
	validBody  = `{"email":"  A@Example.com ","password":"password1"}`
)

type fakeRepo struct {
	hashes map[string]string
}

func (f *fakeRepo) Create(_ context.Context, email, hash string) (int64, error) {
	if _, ok := f.hashes[email]; ok {
		return 0, ErrEmailTaken
	}
	f.hashes[email] = hash
	return 1, nil
}

func (f *fakeRepo) ByEmail(_ context.Context, email string) (User, string, error) {
	hash, ok := f.hashes[email]
	if !ok {
		return User{}, "", ErrNotFound
	}
	return User{ID: 1, Email: email}, hash, nil
}

func (f *fakeRepo) ByID(_ context.Context, id int64) (User, error) {
	if id != 1 {
		return User{}, ErrNotFound
	}
	return User{ID: 1, Email: "a@example.com"}, nil
}

func newTestHandler(production bool) *Handler {
	service := NewService(&fakeRepo{hashes: map[string]string{}}, testSecret)
	return NewHandler(service, slog.New(slog.NewTextHandler(io.Discard, nil)), production,
		func(http.ResponseWriter, *http.Request, int64) {})
}

func post(handler http.HandlerFunc, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	handler(rec, req)
	return rec
}

func TestRegisterChecks(t *testing.T) {
	long := strings.Repeat("a", 243) + "@example.com"
	tests := []struct {
		name       string
		body       string
		headers    map[string]string
		wantStatus int
		wantBody   string
	}{
		{"valid, email normalised", validBody, nil, 201, `"email":"a@example.com"`},
		{"same origin", validBody, map[string]string{"Origin": "http://example.com"}, 201, `"id":1`},
		{"foreign origin", validBody, map[string]string{"Origin": "http://evil.test"}, 403, "bad_origin"},
		{"null origin", validBody, map[string]string{"Origin": "null"}, 403, "bad_origin"},
		{"charset is fine", validBody, map[string]string{"Content-Type": "application/json; charset=utf-8"}, 201, `"id":1`},
		{"form content type", validBody, map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, 415, "unsupported_media_type"},
		{"bad JSON", `{`, nil, 400, "invalid_parameter"},
		{"trailing data", validBody + "x", nil, 400, "invalid_parameter"},
		{"missing password", `{"email":"a@example.com"}`, nil, 400, "invalid_parameter"},
		{"body too large", `{"email":"a@example.com","password":"password1","x":"` + strings.Repeat("a", 4<<10) + `"}`, nil, 400, "invalid_parameter"},
		{"not an address", `{"email":"nobody","password":"password1"}`, nil, 400, "invalid_parameter"},
		{"address with a name", `{"email":"Ann <a@example.com>","password":"password1"}`, nil, 400, "invalid_parameter"},
		{"email too long", `{"email":"` + long + `","password":"password1"}`, nil, 400, "invalid_parameter"},
		{"password too short", `{"email":"a@example.com","password":"1234567"}`, nil, 400, "invalid_parameter"},
		{"password too long", `{"email":"a@example.com","password":"` + strings.Repeat("a", 73) + `"}`, nil, 400, "invalid_parameter"},
		{"password is not trimmed", `{"email":"a@example.com","password":"  1234  "}`, nil, 201, `"id":1`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := post(newTestHandler(false).Register, tt.body, tt.headers)
			if rec.Code != tt.wantStatus || !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("got %d %s, want %d with %q", rec.Code, rec.Body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}

func TestLoginRejectsBytesPast72(t *testing.T) {
	h := newTestHandler(false)
	password := strings.Repeat("a", 72)
	post(h.Register, `{"email":"a@example.com","password":"`+password+`"}`, nil)

	if rec := post(h.Login, `{"email":"A@example.com","password":"`+password+`"}`, nil); rec.Code != 200 {
		t.Errorf("exact password: status = %d", rec.Code)
	}
	if rec := post(h.Login, `{"email":"a@example.com","password":"`+password+`x"}`, nil); rec.Code != 401 {
		t.Errorf("longer password: status = %d", rec.Code)
	}
}

func TestLogoutForeignOrigin(t *testing.T) {
	rec := post(newTestHandler(false).Logout, "", map[string]string{"Origin": "http://evil.test"})
	if rec.Code != 403 || len(rec.Result().Cookies()) != 0 {
		t.Errorf("status = %d, cookies = %d", rec.Code, len(rec.Result().Cookies()))
	}
}

func TestCookieAttributes(t *testing.T) {
	for _, production := range []bool{false, true} {
		h := newTestHandler(production)
		tests := []struct {
			name       string
			rec        *httptest.ResponseRecorder
			wantMaxAge int
		}{
			{"register", post(h.Register, validBody, nil), 24 * 60 * 60},
			{"login", post(h.Login, validBody, nil), 24 * 60 * 60},
			{"logout", post(h.Logout, "", nil), -1},
		}
		for _, tt := range tests {
			cookies := tt.rec.Result().Cookies()
			if len(cookies) != 1 {
				t.Fatalf("%s: %d cookies, status %d", tt.name, len(cookies), tt.rec.Code)
			}
			c := cookies[0]
			if c.Name != "eia_session" || c.Path != "/" || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode ||
				c.Secure != production || c.MaxAge != tt.wantMaxAge {
				t.Errorf("%s (production %v): wrong attributes: name %q path %q httpOnly %v sameSite %v secure %v maxAge %d",
					tt.name, production, c.Name, c.Path, c.HttpOnly, c.SameSite, c.Secure, c.MaxAge)
			}
		}
	}
}

func TestRequireAuth(t *testing.T) {
	h := newTestHandler(false)
	protected := h.RequireAuth(http.HandlerFunc(h.Me))

	sign := func(method jwt.SigningMethod, secret string, claims jwt.RegisteredClaims) string {
		token, err := jwt.NewWithClaims(method, claims).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	later := jwt.NewNumericDate(time.Now().Add(time.Hour))
	valid := jwt.RegisteredClaims{Subject: "1", ExpiresAt: later}

	tests := []struct {
		name  string
		token string
		want  int
	}{
		{"valid", sign(jwt.SigningMethodHS256, testSecret, valid), 200},
		{"not a token", "nope", 401},
		{"other secret", sign(jwt.SigningMethodHS256, strings.Repeat("x", 32), valid), 401},
		{"HS512", sign(jwt.SigningMethodHS512, testSecret, valid), 401},
		{"no exp", sign(jwt.SigningMethodHS256, testSecret, jwt.RegisteredClaims{Subject: "1"}), 401},
		{"subject is not a number", sign(jwt.SigningMethodHS256, testSecret, jwt.RegisteredClaims{Subject: "ann", ExpiresAt: later}), 401},
		{"user is gone", sign(jwt.SigningMethodHS256, testSecret, jwt.RegisteredClaims{Subject: "2", ExpiresAt: later}), 401},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
			req.AddCookie(&http.Cookie{Name: "eia_session", Value: tt.token})
			rec := httptest.NewRecorder()
			protected.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestRateLimit(t *testing.T) {
	h := newTestHandler(false)
	now := time.Now()
	h.limiter.now = func() time.Time { return now }

	for i := range requestsPerMinute {
		if rec := post(h.Login, validBody, nil); rec.Code != 401 {
			t.Fatalf("request %d: status = %d", i+1, rec.Code)
		}
	}
	// Register shares the count with login.
	rec := post(h.Register, validBody, nil)
	if rec.Code != 429 || rec.Header().Get("Retry-After") != "60" || !strings.Contains(rec.Body.String(), "too_many_requests") {
		t.Errorf("got %d, Retry-After %q, %s", rec.Code, rec.Header().Get("Retry-After"), rec.Body)
	}

	now = now.Add(time.Minute)
	if rec := post(h.Login, validBody, nil); rec.Code != 401 {
		t.Errorf("after a minute: status = %d", rec.Code)
	}
	if len(h.limiter.windows) != 1 {
		t.Errorf("old entries not dropped: %d", len(h.limiter.windows))
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name       string
		production bool
		forwarded  string
		want       string
	}{
		{"development ignores the header", false, "203.0.113.7", "192.0.2.1"},
		{"production takes the first entry", true, "203.0.113.7, 10.0.0.1", "203.0.113.7"},
		{"production without the header", true, "", "192.0.2.1"},
		{"production with junk", true, "junk", "192.0.2.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			req.Header.Set("X-Forwarded-For", tt.forwarded)
			if got := newTestHandler(tt.production).clientIP(req); got != tt.want {
				t.Errorf("clientIP = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSignInHook(t *testing.T) {
	var signedIn []int64
	h := NewHandler(NewService(&fakeRepo{hashes: map[string]string{}}, testSecret), slog.New(slog.NewTextHandler(io.Discard, nil)), false,
		func(_ http.ResponseWriter, _ *http.Request, id int64) { signedIn = append(signedIn, id) })

	post(h.Register, validBody, nil)
	post(h.Login, validBody, nil)
	post(h.Register, validBody, nil) // email taken
	post(h.Login, `{"email":"a@example.com","password":"wrong-password"}`, nil)

	if len(signedIn) != 2 {
		t.Errorf("hook ran %d times, want 2 (only for successful sign-ins)", len(signedIn))
	}
}
