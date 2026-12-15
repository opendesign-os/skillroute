package rest

import (
	"net/http"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/problem"
)

func typed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.ContentLength != 0 && simple(request.Header.Get("Content-Type")) {
			Refuse(writer, request, problem.Fail(http.StatusUnsupportedMediaType, unsupported))
			return
		}
		next.ServeHTTP(writer, request)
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
