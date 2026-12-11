package search

import (
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

const minSuggestRunes = 2

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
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
