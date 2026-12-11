package catalog

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

const (
	defaultPageSize = 24
	maxPageSize     = 60
	maxQueryRunes   = 100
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
	query, err := parseQuery(r.URL.Query())
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", err.Error())
		return
	}
	options, err := h.service.Filters(r.Context(), query)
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

// parseQuery validates q, the free-text search term shared by GET /api/products and
// GET /api/filters (D69's matching, same as the old GET /api/search). A blank q counts as not given.
func parseQuery(q url.Values) (string, error) {
	query := strings.TrimSpace(q.Get("q"))
	if utf8.RuneCountInString(query) > maxQueryRunes {
		return "", fmt.Errorf("q must be at most %d characters", maxQueryRunes)
	}
	return query, nil
}

// parseParams validates the query string. An empty value counts as not given.
func parseParams(q url.Values) (Params, error) {
	query, err := parseQuery(q)
	if err != nil {
		return Params{}, err
	}

	p := Params{
		Query:            query,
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
	} else if query != "" {
		// Relevance is the default order for a text search; an explicit sort still wins.
		p.Sort = relevanceSort
	}

	if p.PriceMin, err = httpx.QueryInt(q, "price_min", 0); err != nil {
		return Params{}, err
	}
	if p.PriceMax, err = httpx.QueryInt(q, "price_max", 0); err != nil {
		return Params{}, err
	}
	if p.PriceMin != nil && p.PriceMax != nil && *p.PriceMin > *p.PriceMax {
		return Params{}, errors.New("price_min must not be greater than price_max")
	}

	page, err := httpx.QueryInt(q, "page", 1)
	if err != nil {
		return Params{}, err
	}
	if page != nil {
		p.Page = *page
	}
	pageSize, err := httpx.QueryInt(q, "page_size", 1)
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
