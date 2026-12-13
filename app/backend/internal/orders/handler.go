package orders

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/payment"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

type Handler struct {
	service *Service
	// userID reads the signed-in user that the sign-in middleware put in the context.
	userID func(context.Context) (int64, bool)
	logger *slog.Logger
}

func NewHandler(service *Service, userID func(context.Context) (int64, bool), logger *slog.Logger) *Handler {
	return &Handler{service: service, userID: userID, logger: logger}
}

// Checkout must run behind the sign-in middleware, as List and Get must.
func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	if !httpx.SameOrigin(w, r) || !httpx.RequireJSON(w, r) {
		return
	}
	var body struct {
		Method        string `json:"method"`
		TestCard      string `json:"test_card"`
		ExpectedCents *int   `json:"expected_total_cents"`
	}
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		invalid(w, "send a JSON body with method and expected_total_cents")
		return
	}
	switch {
	case body.Method != payment.MethodCard && body.Method != payment.MethodPayPal && body.Method != payment.MethodBank:
		invalid(w, "method must be card, paypal or bank")
		return
	case body.Method == payment.MethodCard && body.TestCard != payment.TestCardSuccess && body.TestCard != payment.TestCardDeclined:
		invalid(w, "test_card must be success or declined")
		return
	case body.ExpectedCents == nil || *body.ExpectedCents < 0:
		invalid(w, "expected_total_cents must be a whole number, at least 0")
		return
	}

	userID, _ := h.userID(r.Context())
	order, err := h.service.Checkout(r.Context(), userID,
		Payment{Method: body.Method, TestCard: body.TestCard, ExpectedCents: *body.ExpectedCents})
	h.respond(w, http.StatusCreated, order, err)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, _ := h.userID(r.Context())
	orders, err := h.service.Orders(r.Context(), userID)
	h.respond(w, http.StatusOK, struct {
		Items []Order `json:"items"`
	}{httpx.OrEmpty(orders)}, err)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.respond(w, 0, nil, ErrNotFound)
		return
	}
	userID, _ := h.userID(r.Context())
	order, err := h.service.Order(r.Context(), userID, id)
	h.respond(w, http.StatusOK, order, err)
}

// respond writes body with status, or the error. Orders hold license keys, so nothing may cache them.
func (h *Handler) respond(w http.ResponseWriter, status int, body any, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, ErrCartEmpty):
		httpx.WriteError(w, http.StatusConflict, "cart_empty", err.Error())
	case errors.Is(err, ErrCartChanged):
		httpx.WriteError(w, http.StatusConflict, "cart_changed", err.Error())
	case errors.Is(err, payment.ErrDeclined):
		httpx.WriteError(w, http.StatusPaymentRequired, "payment_declined", err.Error())
	case err != nil:
		h.logger.Error("orders", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error")
	default:
		w.Header().Set("Cache-Control", "no-store")
		httpx.WriteJSON(w, status, body)
	}
}

func invalid(w http.ResponseWriter, message string) {
	httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", message)
}
