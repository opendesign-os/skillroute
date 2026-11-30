package middlewares

import (
	"net/http"
	"strings"
)

func Typed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength != 0 && simple(r.Header.Get("Content-Type")) {
			refuse(w, http.StatusUnsupportedMediaType, unsupported)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func simple(contentType string) bool {
	media, _, _ := strings.Cut(strings.ToLower(contentType), ";")
	switch strings.TrimSpace(media) {
	case "", "text/plain", "application/x-www-form-urlencoded", "multipart/form-data":
		return true
	}
	return false
}
