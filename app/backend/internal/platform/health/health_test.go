package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type deadlinePinger struct{ left time.Duration }

func (p *deadlinePinger) Ping(ctx context.Context) error {
	deadline, _ := ctx.Deadline()
	p.left = time.Until(deadline)
	return nil
}

func TestHandlerPingTimeout(t *testing.T) {
	pinger := &deadlinePinger{}
	Handler(pinger).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if pinger.left < 4*time.Second || pinger.left > 5*time.Second {
		t.Errorf("ping timeout = %v, want 5s", pinger.left)
	}
}

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

func TestHandler(t *testing.T) {
	tests := []struct {
		name       string
		pinger     fakePinger
		wantStatus int
		wantBody   string
	}{
		{"healthy database", fakePinger{}, http.StatusOK, `{"status":"ok","db":"ok"}`},
		{"failing database", fakePinger{err: errors.New("down")}, http.StatusServiceUnavailable, `{"status":"error","db":"error"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Handler(tt.pinger).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}
