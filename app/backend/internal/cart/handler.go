package cart

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/constants"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

// TokenParser reads the user id from a sign-in token.
type TokenParser interface {
	ParseToken(token string) (int64, error)
}

type Handler struct {
	service    *Service
	tokens     TokenParser
	logger     *slog.Logger
	production bool
}

func NewHandler(service *Service, tokens TokenParser, logger *slog.Logger, production bool) *Handler {
	return &Handler{service: service, tokens: tokens, logger: logger, production: production}
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	owner, _ := h.owner(r)
	cart, err := h.service.Get(r.Context(), owner)
	h.respond(w, cart, err, "")
}

func (h *Handler) Add(w http.ResponseWriter, r *http.Request) {
	var body struct {
		OfferID int64 `json:"offer_id"`
	}
	if !httpx.SameOrigin(w, r) || !httpx.RequireJSON(w, r) {
		return
	}
	if err := httpx.DecodeJSON(w, r, &body); err != nil || body.OfferID < 1 {
		invalid(w, "send a JSON body with offer_id")
		return
	}

	owner, token := h.owner(r)
	if owner.UserID == 0 && owner.TokenHash == nil {
		token = newToken()
		owner.TokenHash = hashToken(token)
	}
	cart, err := h.service.Add(r.Context(), owner, body.OfferID)
	h.respond(w, cart, err, token)
}

func (h *Handler) SetQuantity(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Quantity int `json:"quantity"`
	}
	if !httpx.SameOrigin(w, r) || !httpx.RequireJSON(w, r) {
		return
	}
	offerID, ok := pathOfferID(w, r)
	if !ok {
		return
	}
	if err := httpx.DecodeJSON(w, r, &body); err != nil || body.Quantity < 1 {
		invalid(w, "send a JSON body with a quantity of at least 1")
		return
	}

	owner, token := h.owner(r)
	cart, err := h.service.SetQuantity(r.Context(), owner, offerID, body.Quantity)
	h.respond(w, cart, err, token)
}

func (h *Handler) Remove(w http.ResponseWriter, r *http.Request) {
	if !httpx.SameOrigin(w, r) {
		return
	}
	offerID, ok := pathOfferID(w, r)
	if !ok {
		return
	}
	owner, token := h.owner(r)
	cart, err := h.service.Remove(r.Context(), owner, offerID)
	h.respond(w, cart, err, token)
}

// MergeOnSignIn moves the guest cart of the request to the user and clears the cookie.
// A failure is only logged, so it never stops a sign-in; the cookie then stays.
func (h *Handler) MergeOnSignIn(w http.ResponseWriter, r *http.Request, userID int64) {
	cookie, err := r.Cookie(constants.CartCookieName)
	if err != nil {
		return
	}
	if err := h.service.Merge(r.Context(), userID, cookie.Value); err != nil {
		h.logger.Error("merge guest cart", "error", err)
		return
	}
	http.SetCookie(w, h.cookie("", -1))
}

// owner is the signed-in account, else the guest of the cart cookie. token is that
// cookie's value, and empty for an account.
func (h *Handler) owner(r *http.Request) (owner Owner, token string) {
	if cookie, err := r.Cookie(constants.AuthCookieName); err == nil {
		if id, err := h.tokens.ParseToken(cookie.Value); err == nil {
			return Owner{UserID: id}, ""
		}
	}
	if cookie, err := r.Cookie(constants.CartCookieName); err == nil && cookie.Value != "" {
		return Owner{TokenHash: hashToken(cookie.Value)}, cookie.Value
	}
	return Owner{}, ""
}

// respond writes the cart or the error. A guest's token renews the cookie after a change.
func (h *Handler) respond(w http.ResponseWriter, cart Cart, err error, token string) {
	switch {
	case errors.Is(err, ErrOfferNotFound), errors.Is(err, ErrNotInCart):
		httpx.WriteError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, ErrOutOfStock):
		httpx.WriteError(w, http.StatusConflict, "out_of_stock", err.Error())
	case errors.Is(err, ErrQuantityLimit):
		httpx.WriteError(w, http.StatusConflict, "quantity_limit", err.Error())
	case errors.Is(err, ErrCartFull):
		httpx.WriteError(w, http.StatusConflict, "cart_full", err.Error())
	case err != nil:
		h.logger.Error("cart", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error")
	default:
		if token != "" {
			http.SetCookie(w, h.cookie(token, int(guestLifetime.Seconds())))
		}
		httpx.WriteJSON(w, http.StatusOK, cart)
	}
}

func (h *Handler) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     constants.CartCookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.production,
		SameSite: http.SameSiteLaxMode,
	}
}

func pathOfferID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "offer_id"), 10, 64)
	if err != nil || id < 1 {
		invalid(w, "offer_id must be a whole number, at least 1")
		return 0, false
	}
	return id, true
}

func invalid(w http.ResponseWriter, message string) {
	httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", message)
}
