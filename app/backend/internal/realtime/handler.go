package realtime

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/constants"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

const (
	// Below the 55 s after which hosting proxies close an idle connection.
	pingInterval = 25 * time.Second
	ioTimeout    = 10 * time.Second
)

// TokenParser reads the user id from a sign-in token.
type TokenParser interface {
	ParseToken(token string) (int64, error)
}

type Handler struct {
	hub    *Hub
	tokens TokenParser
	logger *slog.Logger

	pingInterval time.Duration
	ioTimeout    time.Duration
}

func NewHandler(hub *Hub, tokens TokenParser, logger *slog.Logger) *Handler {
	return &Handler{hub: hub, tokens: tokens, logger: logger, pingInterval: pingInterval, ioTimeout: ioTimeout}
}

// ServeHTTP upgrades a signed-in request and then only sends, until either side ends it.
// shortcut: the sign-in is checked at the handshake only, so a connection outlives an expired
// token; it carries no data. Close it on expiry if the events ever do.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.signedIn(r)
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
		return
	}
	if !httpx.SameOrigin(w, r) {
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		// Accept has already answered.
		h.logger.Debug("websocket handshake", "error", err)
		return
	}
	defer conn.CloseNow() //nolint:errcheck // the connection is finished either way

	c := h.hub.add(userID)
	if c == nil {
		_ = conn.Close(websocket.StatusGoingAway, "server shutting down")
		return
	}
	defer h.hub.remove(userID, c)

	// CloseRead reads in the background, which answers pings and notices a closed connection.
	ctx := conn.CloseRead(r.Context())
	ticker := time.NewTicker(h.pingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case event, open := <-c.send:
			if !open {
				_ = conn.Close(websocket.StatusGoingAway, "closed by the server")
				return
			}
			err = h.withTimeout(ctx, func(ctx context.Context) error {
				return wsjson.Write(ctx, conn, map[string]string{"type": event})
			})
		case <-ticker.C:
			err = h.withTimeout(ctx, conn.Ping)
		}
		if err != nil {
			return
		}
	}
}

func (h *Handler) signedIn(r *http.Request) (int64, bool) {
	cookie, err := r.Cookie(constants.AuthCookieName)
	if err != nil {
		return 0, false
	}
	userID, err := h.tokens.ParseToken(cookie.Value)
	return userID, err == nil
}

func (h *Handler) withTimeout(ctx context.Context, do func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, h.ioTimeout)
	defer cancel()
	return do(ctx)
}
