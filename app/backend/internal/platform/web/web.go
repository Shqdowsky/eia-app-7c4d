package web

import (
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

// Paths that belong to the backend. They never fall back to index.html.
var reservedPrefixes = []string{"/api", "/ws", "/healthz"}

const (
	indexFile      = "index.html"
	cacheNone      = "no-cache"
	cacheImmutable = "public, max-age=31536000, immutable"
)

// Handler serves the built frontend from dir. Unknown routes get index.html so that
// client-side routes work on refresh. A missing dir is logged and not fatal.
func Handler(dir string, logger *slog.Logger) http.Handler {
	root := os.DirFS(dir)
	if _, err := fs.Stat(root, indexFile); err != nil {
		logger.Warn("frontend build not found; serving no frontend", "dir", dir)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			httpx.MethodNotAllowed(w, r)
			return
		}
		if isReserved(r.URL.Path) || hasTraversal(r.URL.Path) {
			httpx.NotFound(w, r)
			return
		}

		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name != "" && serveFile(w, r, root, name) {
			return
		}

		// A missing asset or image must be a real 404, otherwise the browser gets HTML instead of it.
		if strings.HasPrefix(name, "assets/") || isImage(name) {
			httpx.NotFound(w, r)
			return
		}
		if !serveFile(w, r, root, indexFile) {
			httpx.NotFound(w, r)
		}
	})
}

func isImage(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".avif", ".gif", ".svg", ".ico":
		return true
	}
	return false
}

func isReserved(urlPath string) bool {
	for _, prefix := range reservedPrefixes {
		if urlPath == prefix || strings.HasPrefix(urlPath, prefix+"/") {
			return true
		}
	}
	return false
}

func hasTraversal(urlPath string) bool {
	if strings.Contains(urlPath, `\`) {
		return true
	}
	for _, part := range strings.Split(urlPath, "/") {
		if part == ".." {
			return true
		}
	}
	return false
}

// serveFile writes the file and reports whether it did. Directories are not served.
func serveFile(w http.ResponseWriter, r *http.Request, root fs.FS, name string) bool {
	file, err := root.Open(name)
	if err != nil {
		return false
	}
	defer file.Close()

	info, err := file.Stat()
	seeker, ok := file.(io.ReadSeeker)
	if err != nil || info.IsDir() || !ok {
		return false
	}

	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", cacheImmutable)
	} else {
		w.Header().Set("Cache-Control", cacheNone)
	}
	http.ServeContent(w, r, name, info.ModTime(), seeker)
	return true
}
