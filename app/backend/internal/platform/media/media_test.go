package media

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	const cache = "public, max-age=3600"
	handler := Handler()

	tests := []struct {
		name   string
		method string
		target string
		status int
	}{
		{"image", http.MethodGet, "/banners/banner-1.jpg", 200},
		{"head", http.MethodHead, "/banners/banner-1.jpg", 200},
		{"missing", http.MethodGet, "/banners/missing.jpg", 404},
		{"folder", http.MethodGet, "/banners/", 404},
		{"traversal", http.MethodGet, "/banners/../media.go", 404},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.target, nil))

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
			if tt.status == 404 {
				if !strings.Contains(rec.Body.String(), `"code":"not_found"`) || rec.Header().Get("Cache-Control") == cache {
					t.Errorf("cache %q, body %s", rec.Header().Get("Cache-Control"), rec.Body)
				}
				return
			}
			if got := rec.Header().Get("Content-Type"); got != "image/jpeg" {
				t.Errorf("Content-Type = %q", got)
			}
			if got := rec.Header().Get("Cache-Control"); got != cache {
				t.Errorf("Cache-Control = %q", got)
			}
			if empty := rec.Body.Len() == 0; empty != (tt.method == http.MethodHead) {
				t.Errorf("body length = %d", rec.Body.Len())
			}
		})
	}
}
