package api

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
)

func Console(dir string, next http.Handler) http.Handler {
	if dir == "" {
		return next
	}
	files := os.DirFS(dir)
	static := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if info, err := fs.Stat(files, name); err == nil && info.Mode().IsRegular() && name != "index.html" {
			if strings.HasPrefix(name, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			static.ServeHTTP(w, r)
			return
		}
		if strings.Contains(r.Header.Get("Accept"), "text/html") && !documented(r.URL.Path) {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, files, "index.html")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func documented(route string) bool {
	return route == "/docs" || strings.HasPrefix(route, "/docs/") || strings.HasPrefix(route, "/openapi")
}
