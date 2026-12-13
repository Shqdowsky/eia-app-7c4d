package catalog

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/auth"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/constants"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/server"
)

const (
	testSecret  = "test-only-secret-of-at-least-32-bytes"
	credentials = `{"email":"buyer@example.com","password":"correct-password"}`
)

type call func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder

// authAPI returns a client for the real router on an empty database.
func authAPI(t *testing.T) call {
	t.Helper()
	pool := testPool(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	authHandler := auth.NewHandler(auth.NewService(auth.NewRepository(pool), testSecret), logger, false, func(http.ResponseWriter, *http.Request, int64) {})
	router := server.NewRouter(server.Deps{
		Logger:   logger,
		DB:       fakePinger{},
		Catalog:  NewHandler(nil, logger),
		Suggest:  fakeSearch{},
		Home:     fakeHome{},
		Auth:     authHandler,
		Cart:     fakeCart{},
		Orders:   fakeOrders{},
		Live:     http.NotFoundHandler(),
		Media:    http.NotFoundHandler(),
		Frontend: http.NotFoundHandler(),
	})

	return func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
}

// register signs up the test user and returns the sign-in cookie.
func register(t *testing.T, api call) *http.Cookie {
	t.Helper()
	rec := api(http.MethodPost, "/api/auth/register", credentials, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register: status = %d, body %s", rec.Code, rec.Body)
	}
	return authCookie(t, rec)
}

func authCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == constants.AuthCookieName {
			return c
		}
	}
	t.Fatal("response sets no auth cookie")
	return nil
}

func TestAuthHappyPath(t *testing.T) {
	api := authAPI(t)
	cookie := register(t, api)

	me := api(http.MethodGet, "/api/me", "", cookie)
	if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), `"email":"buyer@example.com"`) {
		t.Errorf("me: status = %d, body %s", me.Code, me.Body)
	}

	out := api(http.MethodPost, "/api/auth/logout", "", cookie)
	if out.Code != http.StatusNoContent {
		t.Fatalf("logout: status = %d", out.Code)
	}
	if c := authCookie(t, out); c.Value != "" || c.MaxAge >= 0 {
		t.Error("logout did not clear the cookie")
	}
}

func TestAuthRejected(t *testing.T) {
	api := authAPI(t)
	register(t, api)

	tests := []struct {
		name, path, body string
		status           int
		code             string
	}{
		{"same email again", "/api/auth/register", credentials, 409, "email_taken"},
		{"wrong password", "/api/auth/login", `{"email":"buyer@example.com","password":"wrong-password"}`, 401, "invalid_credentials"},
		{"unknown email", "/api/auth/login", `{"email":"nobody@example.com","password":"correct-password"}`, 401, "invalid_credentials"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := api(http.MethodPost, tt.path, tt.body, nil)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), `"code":"`+tt.code+`"`) {
				t.Errorf("status = %d, body %s; want %d %s", rec.Code, rec.Body, tt.status, tt.code)
			}
		})
	}
}

func TestAuthBadTokens(t *testing.T) {
	api := authAPI(t)
	valid := register(t, api).Value

	// sign makes a token for the registered user, so only the named fault can get it refused.
	sign := func(method jwt.SigningMethod, key any, expires time.Time) string {
		var claims jwt.RegisteredClaims
		if _, _, err := jwt.NewParser().ParseUnverified(valid, &claims); err != nil {
			t.Fatal("cannot read the issued token")
		}
		claims.ExpiresAt = jwt.NewNumericDate(expires)
		token, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}

	// Change the first character of the signature; the last one has unused bits.
	i := strings.LastIndex(valid, ".") + 1
	swapped := "A"
	if valid[i] == 'A' {
		swapped = "B"
	}

	tests := []struct{ name, token string }{
		{"no cookie", ""},
		{"expired", sign(jwt.SigningMethodHS256, []byte(testSecret), time.Now().Add(-time.Hour))},
		{"tampered signature", valid[:i] + swapped + valid[i+1:]},
		{"alg none", sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, time.Now().Add(time.Hour))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cookie *http.Cookie
			if tt.token != "" {
				cookie = &http.Cookie{Name: constants.AuthCookieName, Value: tt.token}
			}
			if rec := api(http.MethodGet, "/api/me", "", cookie); rec.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", rec.Code)
			}
		})
	}
}
