package home

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

const (
	defaultLimit = 10
	maxLimit     = 20
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

type list[T any] struct {
	Items []T `json:"items"`
}

func (h *Handler) Banners(w http.ResponseWriter, r *http.Request) {
	banners, err := h.service.Banners(r.Context())
	respond(h, w, "load banners", banners, err)
}

func (h *Handler) Categories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.Categories(r.Context())
	respond(h, w, "load categories", categories, err)
}

func (h *Handler) BestSellers(w http.ResponseWriter, r *http.Request) {
	h.products(w, r, "load best sellers", h.service.BestSellers)
}

func (h *Handler) Popular(w http.ResponseWriter, r *http.Request) {
	h.products(w, r, "load popular products", h.service.Popular)
}

func (h *Handler) Genres(w http.ResponseWriter, r *http.Request) {
	genres, err := h.service.Genres(r.Context())
	respond(h, w, "load genres", genres, err)
}

// products handles the two product blocks, which take the same product_type and limit.
func (h *Handler) products(w http.ResponseWriter, r *http.Request, action string,
	load func(context.Context, string, int) ([]Product, error)) {
	q := r.URL.Query()
	limit, err := httpx.QueryInt(q, "limit", 1)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", err.Error())
		return
	}
	n := defaultLimit
	if limit != nil {
		n = min(*limit, maxLimit)
	}
	// Postgres rejects NUL bytes and invalid UTF-8; replaced, they simply match nothing.
	productType := strings.ReplaceAll(strings.ToValidUTF8(q.Get("product_type"), "�"), "\x00", "�")

	products, err := load(r.Context(), productType, n)
	respond(h, w, action, products, err)
}

func respond[T any](h *Handler, w http.ResponseWriter, action string, items []T, err error) {
	if err != nil {
		h.logger.Error(action, "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, list[T]{Items: items})
}
