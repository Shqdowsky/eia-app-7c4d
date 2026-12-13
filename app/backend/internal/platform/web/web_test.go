package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	dir := t.TempDir()
	webDir := filepath.Join(dir, "dist")

	files := map[string]string{
		filepath.Join(webDir, "index.html"):         "<html>app</html>",
		filepath.Join(webDir, "robots.txt"):         "User-agent: *",
		filepath.Join(webDir, "assets", "app-1.js"): "console.log(1)",
		filepath.Join(dir, "secret.txt"):            "top secret",
	}
	for name, content := range files {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return Handler(webDir, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestHandler(t *testing.T) {
	handler := newTestHandler(t)

	tests := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantBody   string
		wantCache  string
	}{
		{"existing file", http.MethodGet, "/robots.txt", 200, "User-agent: *", "no-cache"},
		{"index", http.MethodGet, "/", 200, "<html>app</html>", "no-cache"},
		{"hashed asset", http.MethodGet, "/assets/app-1.js", 200, "console.log(1)", "public, max-age=31536000, immutable"},
		{"unknown route falls back to index", http.MethodGet, "/store/filters", 200, "<html>app</html>", "no-cache"},
		{"head falls back to index", http.MethodHead, "/product/witcher", 200, "", "no-cache"},
		{"unknown api path is JSON 404", http.MethodGet, "/api/nope", 404, `"code":"not_found"`, ""},
		{"unknown ws path is JSON 404", http.MethodGet, "/ws", 404, `"code":"not_found"`, ""},
		{"missing asset is 404", http.MethodGet, "/assets/old-2.js", 404, `"code":"not_found"`, ""},
		{"missing image is 404", http.MethodGet, "/missing.jpg", 404, `"code":"not_found"`, ""},
		{"missing image in upper case is 404", http.MethodGet, "/x/missing.PNG", 404, `"code":"not_found"`, ""},
		{"missing favicon is 404", http.MethodGet, "/favicon.ico", 404, `"code":"not_found"`, ""},
		{"page route still gets index", http.MethodGet, "/store", 200, "<html>app</html>", "no-cache"},
		{"traversal is refused", http.MethodGet, "/../secret.txt", 404, `"code":"not_found"`, ""},
		{"nested traversal is refused", http.MethodGet, "/assets/../../secret.txt", 404, `"code":"not_found"`, ""},
		{"backslash traversal is refused", http.MethodGet, `/..\secret.txt`, 404, `"code":"not_found"`, ""},
		{"post is not allowed", http.MethodPost, "/", 405, `"code":"method_not_allowed"`, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/", nil)
			req.URL.Path = tt.target
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.wantBody)
			}
			if strings.Contains(rec.Body.String(), "top secret") {
				t.Error("file outside WEB_DIR was served")
			}
			if tt.wantCache != "" && rec.Header().Get("Cache-Control") != tt.wantCache {
				t.Errorf("Cache-Control = %q, want %q", rec.Header().Get("Cache-Control"), tt.wantCache)
			}
		})
	}
}

func TestHandlerMissingWebDir(t *testing.T) {
	handler := Handler(filepath.Join(t.TempDir(), "does-not-exist"), slog.New(slog.NewTextHandler(io.Discard, nil)))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}
