package realtime

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/constants"
	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

type fakeTokens struct{}

func (fakeTokens) ParseToken(token string) (int64, error) {
	switch token {
	case "one":
		return 1, nil
	case "two":
		return 2, nil
	}
	return 0, errors.New("bad token")
}

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

// start serves the handler behind the same middleware as the router.
func start(t *testing.T, configure func(*Handler)) (*Hub, string) {
	t.Helper()
	hub := NewHub()
	handler := NewHandler(hub, fakeTokens{}, discard)
	if configure != nil {
		configure(handler)
	}
	server := httptest.NewServer(httpx.Recover(discard)(httpx.RequestLogger(discard)(handler)))
	t.Cleanup(server.Close)
	t.Cleanup(hub.Close)
	return hub, server.URL
}

func dial(t *testing.T, url, token, origin string) (*websocket.Conn, int, error) {
	t.Helper()
	header := http.Header{}
	if token != "" {
		header.Set("Cookie", constants.AuthCookieName+"="+token)
	}
	if origin != "" {
		header.Set("Origin", origin)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, response, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
	status := 0
	if response != nil {
		status = response.StatusCode
	}
	if err == nil {
		t.Cleanup(func() { _ = conn.CloseNow() })
	}
	return conn, status, err
}

// connections waits until the hub holds want connections of the user.
func connections(t *testing.T, hub *Hub, userID int64, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		hub.mu.Lock()
		got := len(hub.clients[userID])
		hub.mu.Unlock()
		if got == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("user %d has %d connections, want %d", userID, got, want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func read(conn *websocket.Conn, wait time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	_, data, err := conn.Read(ctx)
	return strings.TrimSpace(string(data)), err
}

func TestHandshake(t *testing.T) {
	_, url := start(t, nil)
	tests := []struct {
		name, token, origin string
		status              int
	}{
		{"signed in, same origin", "one", url, 101},
		{"no origin header", "one", "", 101},
		{"no cookie", "", "", 401},
		{"bad token", "forged", "", 401},
		{"foreign origin", "one", "http://evil.test", 403},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, status, err := dial(t, url, tt.token, tt.origin)
			if status != tt.status || (err == nil) != (tt.status == 101) {
				t.Errorf("status = %d, err %v; want %d", status, err, tt.status)
			}
		})
	}
}

func TestDelivery(t *testing.T) {
	hub, url := start(t, nil)
	first, _, err1 := dial(t, url, "one", "")
	second, _, err2 := dial(t, url, "one", "")
	other, _, err3 := dial(t, url, "two", "")
	if err := errors.Join(err1, err2, err3); err != nil {
		t.Fatal(err)
	}
	connections(t, hub, 1, 2)
	connections(t, hub, 2, 1)

	hub.Notify(1, constants.EventCartInvalidated)
	for _, conn := range []*websocket.Conn{first, second} {
		if got, err := read(conn, 5*time.Second); got != `{"type":"cart.invalidated"}` {
			t.Errorf("read %q, %v", got, err)
		}
	}
	if got, err := read(other, 200*time.Millisecond); err == nil {
		t.Errorf("another user got %q", got)
	}

	_ = first.Close(websocket.StatusNormalClosure, "")
	connections(t, hub, 1, 1)
}

// A client that never reads does not answer pings.
func TestDeadClientIsDropped(t *testing.T) {
	hub, url := start(t, func(h *Handler) {
		h.pingInterval, h.ioTimeout = 20*time.Millisecond, 100*time.Millisecond
	})
	if _, _, err := dial(t, url, "one", ""); err != nil {
		t.Fatal(err)
	}
	connections(t, hub, 1, 0)
}

func TestSlowClientIsDropped(t *testing.T) {
	hub := NewHub()
	c := hub.add(1)
	for range sendBuffer + 1 {
		hub.Notify(1, constants.EventCartInvalidated)
	}
	for range c.send {
		// Ranging ends only because the hub closed the channel.
	}
	connections(t, hub, 1, 0)
	hub.remove(1, c)
	hub.Close()
}

func TestClose(t *testing.T) {
	hub, url := start(t, nil)
	conn, _, err := dial(t, url, "one", "")
	if err != nil {
		t.Fatal(err)
	}
	connections(t, hub, 1, 1)

	closed := make(chan error, 1)
	go func() {
		_, err := read(conn, 5*time.Second)
		closed <- err
	}()
	hub.Close()

	if status := websocket.CloseStatus(<-closed); status != websocket.StatusGoingAway {
		t.Errorf("close status = %v", status)
	}
	late, _, err := dial(t, url, "one", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := read(late, 5*time.Second); websocket.CloseStatus(err) != websocket.StatusGoingAway {
		t.Errorf("a connection after Close: %v", err)
	}
}
