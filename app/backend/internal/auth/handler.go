package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/constants"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

const (
	maxBody           = 4 << 10
	requestsPerMinute = 10
)

type userIDKey struct{}

// UserID returns the signed-in user of a request that went through RequireAuth.
func UserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey{}).(int64)
	return id, ok
}

type Handler struct {
	service    *Service
	logger     *slog.Logger
	production bool
	limiter    *limiter
}

func NewHandler(service *Service, logger *slog.Logger, production bool) *Handler {
	return &Handler{service: service, logger: logger, production: production,
		limiter: newLimiter(requestsPerMinute, time.Minute)}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	email, password, ok := h.credentials(w, r)
	if !ok {
		return
	}
	user, err := h.service.Register(r.Context(), email, password)
	switch {
	case errors.Is(err, ErrInvalidEmail), errors.Is(err, ErrInvalidPassword):
		httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", err.Error())
	case errors.Is(err, ErrEmailTaken):
		httpx.WriteError(w, http.StatusConflict, "email_taken", err.Error())
	case err != nil:
		h.internalError(w, "register", err)
	default:
		h.signIn(w, http.StatusCreated, user)
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	email, password, ok := h.credentials(w, r)
	if !ok {
		return
	}
	user, err := h.service.Login(r.Context(), email, password)
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		httpx.WriteError(w, http.StatusUnauthorized, "invalid_credentials", err.Error())
	case err != nil:
		h.internalError(w, "log in", err)
	default:
		h.signIn(w, http.StatusOK, user)
	}
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(w, r) {
		return
	}
	http.SetCookie(w, h.cookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	id, _ := UserID(r.Context())
	user, err := h.service.User(r.Context(), id)
	switch {
	case errors.Is(err, ErrNotFound):
		unauthorized(w)
	case err != nil:
		h.internalError(w, "load user", err)
	default:
		httpx.WriteJSON(w, http.StatusOK, user)
	}
}

// RequireAuth lets a request through only with a valid sign-in cookie.
func (h *Handler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(constants.AuthCookieName)
		if err != nil {
			unauthorized(w)
			return
		}
		id, err := h.service.ParseToken(cookie.Value)
		if err != nil {
			unauthorized(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey{}, id)))
	})
}

// credentials runs the checks shared by register and login, and reads the body.
func (h *Handler) credentials(w http.ResponseWriter, r *http.Request) (email, password string, ok bool) {
	if !sameOrigin(w, r) {
		return "", "", false
	}
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		httpx.WriteError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
		return "", "", false
	}
	if allowed, retryAfter := h.limiter.allow(h.clientIP(r)); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(retryAfter.Seconds()))))
		httpx.WriteError(w, http.StatusTooManyRequests, "too_many_requests", "too many attempts, try again later")
		return "", "", false
	}

	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err == nil {
		err = json.Unmarshal(data, &body)
	}
	if err != nil || body.Email == "" || body.Password == "" {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", "send a JSON body with email and password")
		return "", "", false
	}
	return body.Email, body.Password, true
}

// clientIP is the connection's address, except in production, where that is Render's proxy
// and the client is the first X-Forwarded-For entry.
func (h *Handler) clientIP(r *http.Request) string {
	if h.production {
		first, _, _ := strings.Cut(r.Header.Get("X-Forwarded-For"), ",")
		// shortcut: Render may keep a client-sent entry in front, which would get past the limit; verify on the live site.
		if ip := net.ParseIP(strings.TrimSpace(first)); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (h *Handler) signIn(w http.ResponseWriter, status int, user User) {
	token, err := h.service.IssueToken(user.ID)
	if err != nil {
		h.internalError(w, "issue token", err)
		return
	}
	http.SetCookie(w, h.cookie(token, int(tokenLifetime.Seconds())))
	httpx.WriteJSON(w, status, user)
}

func (h *Handler) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     constants.AuthCookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.production,
		SameSite: http.SameSiteLaxMode,
	}
}

func (h *Handler) internalError(w http.ResponseWriter, action string, err error) {
	h.logger.Error(action, "error", err)
	httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error")
}

// sameOrigin refuses requests sent by another site's page. A missing Origin header is allowed.
func sameOrigin(w http.ResponseWriter, r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	if u, err := url.Parse(origin); err == nil && strings.EqualFold(u.Host, r.Host) {
		return true
	}
	httpx.WriteError(w, http.StatusForbidden, "bad_origin", "request from another origin")
	return false
}

func unauthorized(w http.ResponseWriter) {
	httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
}
