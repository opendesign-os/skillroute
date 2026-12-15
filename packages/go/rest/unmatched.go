package rest

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/opendesign-os/skillroute/packages/go/problem"
)

func unmatched(multiplexer *http.ServeMux) http.Handler {
	routed := otelhttp.RouteMiddleware(multiplexer)
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		handler, pattern := multiplexer.Handler(request)
		if pattern != "" {
			routed.ServeHTTP(writer, request)
			return
		}
		handler.ServeHTTP(&rewriter{ResponseWriter: writer, request: request}, request)
	})
}

type rewriter struct {
	http.ResponseWriter
	request *http.Request
	refused bool
}

func (u *rewriter) WriteHeader(status int) {
	switch status {
	case http.StatusNotFound:
		Refuse(u.ResponseWriter, u.request, problem.NotFound("Endpoint not found"))
	case http.StatusMethodNotAllowed:
		Refuse(u.ResponseWriter, u.request, problem.Fail(status, "Method %s not allowed", u.request.Method))
	default:
		u.ResponseWriter.WriteHeader(status)
		return
	}
	u.refused = true
}

func (u *rewriter) Write(data []byte) (int, error) {
	if u.refused {
		return len(data), nil
	}
	return u.ResponseWriter.Write(data)
}
