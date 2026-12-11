package catalog

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

const (
	defaultPageSize = 24
	maxPageSize     = 60
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	params, err := parseParams(r.URL.Query())
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", err.Error())
		return
	}
	list, err := h.service.List(r.Context(), params)
	if err != nil {
		h.internalError(w, "list products", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, list)
}

func (h *Handler) Product(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	detail, err := h.service.Product(r.Context(), slug)
	if errors.Is(err, ErrProductNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "not_found", "product not found")
		return
	}
	if err != nil {
		h.internalError(w, "get product", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, detail)
}

func (h *Handler) Filters(w http.ResponseWriter, r *http.Request) {
	options, err := h.service.Filters(r.Context())
	if err != nil {
		h.internalError(w, "load filters", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, options)
}

func (h *Handler) internalError(w http.ResponseWriter, action string, err error) {
	h.logger.Error(action, "error", err)
	httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error")
}

// parseParams validates the query string. An empty value counts as not given.
func parseParams(q url.Values) (Params, error) {
	p := Params{
		Platforms:        values(q, "platform"),
		Regions:          values(q, "region"),
		Genres:           values(q, "genre"),
		Countries:        values(q, "country"),
		ProductTypes:     values(q, "product_type"),
		OperatingSystems: values(q, "os"),
		Sort:             defaultSort,
		Page:             1,
		PageSize:         defaultPageSize,
	}

	if sort := strings.TrimSpace(q.Get("sort")); sort != "" {
		if _, ok := orderBy[sort]; !ok {
			return Params{}, errors.New("sort must be popularity, newest, price_asc or price_desc")
		}
		p.Sort = sort
	}

	var err error
	if p.PriceMin, err = number(q, "price_min", 0); err != nil {
		return Params{}, err
	}
	if p.PriceMax, err = number(q, "price_max", 0); err != nil {
		return Params{}, err
	}
	if p.PriceMin != nil && p.PriceMax != nil && *p.PriceMin > *p.PriceMax {
		return Params{}, errors.New("price_min must not be greater than price_max")
	}

	page, err := number(q, "page", 1)
	if err != nil {
		return Params{}, err
	}
	if page != nil {
		p.Page = *page
	}
	pageSize, err := number(q, "page_size", 1)
	if err != nil {
		return Params{}, err
	}
	if pageSize != nil {
		p.PageSize = min(*pageSize, maxPageSize)
	}
	return p, nil
}

func values(q url.Values, name string) []string {
	var result []string
	for _, v := range q[name] {
		// Postgres rejects NUL bytes and invalid UTF-8; replaced, they simply match nothing.
		v = strings.ReplaceAll(strings.ToValidUTF8(v, "�"), "\x00", "�")
		if v = strings.TrimSpace(v); v != "" {
			result = append(result, v)
		}
	}
	return result
}

// number returns nil if the parameter is not given.
func number(q url.Values, name string, lowest int) (*int, error) {
	text := strings.TrimSpace(q.Get(name))
	if text == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < lowest {
		return nil, fmt.Errorf("%s must be a whole number, at least %d", name, lowest)
	}
	return &n, nil
}
