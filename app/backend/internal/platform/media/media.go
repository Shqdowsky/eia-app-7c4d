// Package media serves the images that are built into the server.
package media

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

//go:embed files
var files embed.FS

// Handler serves the file at the request path, for example /banners/banner-1.jpg.
func Handler() http.Handler {
	root, err := fs.Sub(files, "files")
	if err != nil {
		panic(err) // only possible if "files" is not a valid path
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		// Stat also fails for invalid paths, such as ones with ".." or a trailing slash.
		info, err := fs.Stat(root, name)
		if err != nil || info.IsDir() {
			httpx.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=3600")
		http.ServeFileFS(w, r, root, name)
	})
}
