package search

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

const (
	defaultPageSize = 24
	maxPageSize     = 60
	maxQueryRunes   = 100
	minSuggestRunes = 2
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	params, err := parseSearchParams(r.URL.Query())
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_parameter", err.Error())
		return
	}
	list, err := h.service.Search(r.Context(), params)
	if err != nil {
		h.internalError(w, "search products", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, list)
}

func (h *Handler) Suggest(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(query) < minSuggestRunes {
		httpx.WriteJSON(w, http.StatusOK, Suggestions{Items: []SuggestItem{}})
		return
	}
	suggestions, err := h.service.Suggest(r.Context(), query)
	if err != nil {
		h.internalError(w, "suggest products", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, suggestions)
}

func (h *Handler) internalError(w http.ResponseWriter, action string, err error) {
	h.logger.Error(action, "error", err)
	httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "internal server error")
}

// parseSearchParams validates the query string. An empty page or page_size counts as not given.
func parseSearchParams(q url.Values) (Params, error) {
	query := strings.TrimSpace(q.Get("q"))
	if query == "" {
		return Params{}, errors.New("q must not be blank")
	}
	if utf8.RuneCountInString(query) > maxQueryRunes {
		return Params{}, fmt.Errorf("q must be at most %d characters", maxQueryRunes)
	}

	p := Params{Query: query, Page: 1, PageSize: defaultPageSize}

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
