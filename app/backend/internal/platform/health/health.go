package health

import (
	"context"
	"net/http"
	"time"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

const pingTimeout = 5 * time.Second

// Pinger is satisfied by *pgxpool.Pool, and by a fake in tests.
type Pinger interface {
	Ping(ctx context.Context) error
}

type response struct {
	Status string `json:"status"`
	DB     string `json:"db"`
}

func Handler(db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), pingTimeout)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			httpx.WriteJSON(w, http.StatusServiceUnavailable, response{Status: "error", DB: "error"})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, response{Status: "ok", DB: "ok"})
	}
}
