package api

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
)

func Console(directory string, next http.Handler) http.Handler {
	if directory == "" {
		return next
	}
	files := os.DirFS(directory)
	static := http.FileServerFS(files)
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Add("Vary", "Accept")
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			next.ServeHTTP(writer, request)
			return
		}
		name := strings.TrimPrefix(path.Clean(request.URL.Path), "/")
		if metadata, err := fs.Stat(files, name); err == nil && metadata.Mode().IsRegular() && name != "index.html" {
			if strings.HasPrefix(name, "assets/") {
				writer.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			static.ServeHTTP(writer, request)
			return
		}
		if strings.Contains(request.Header.Get("Accept"), "text/html") && !documented(request.URL.Path) {
			writer.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(writer, request, files, "index.html")
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func documented(route string) bool {
	return route == "/docs" || strings.HasPrefix(route, "/docs/") || strings.HasPrefix(route, "/openapi")
}
