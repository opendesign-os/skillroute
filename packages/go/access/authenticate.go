package access

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

type callerKey struct{}

func NewContext(ctx context.Context, caller Caller) context.Context {
	return context.WithValue(ctx, callerKey{}, caller)
}

func FromContext(ctx context.Context) Caller {
	caller, _ := ctx.Value(callerKey{}).(Caller)
	return caller
}

func Secure(api huma.API, verifier *Verifier, challenge string) huma.API {
	secured := huma.NewGroup(api)
	secured.UseSimpleModifier(func(operation *huma.Operation) { operation.Security = []map[string][]string{{"bearer": {}}} })
	secured.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		request, writer := humago.Unwrap(ctx)
		if caller, ok := authenticate(writer, request, verifier, challenge); ok {
			next(huma.WithContext(ctx, NewContext(ctx.Context(), caller)))
		}
	})
	return secured
}

func Require(verifier *Verifier, challenge string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if caller, ok := authenticate(writer, request, verifier, challenge); ok {
			next.ServeHTTP(writer, request.WithContext(NewContext(request.Context(), caller)))
		}
	})
}

func authenticate(writer http.ResponseWriter, request *http.Request, verifier *Verifier, challenge string) (Caller, bool) {
	scheme, token, _ := strings.Cut(strings.TrimSpace(request.Header.Get("Authorization")), " ")
	if token = strings.TrimSpace(token); !strings.EqualFold(scheme, "Bearer") || token == "" {
		writer.Header().Set("WWW-Authenticate", challenge)
		rest.Refuse(writer, request, problem.Unauthorized("Bearer token required"))
		return Caller{}, false
	}
	caller, err := verifier.Verify(request.Context(), token)
	if err != nil {
		writer.Header().Set("WWW-Authenticate", challenge+`, error="invalid_token"`)
		rest.Refuse(writer, request, problem.Unauthorized("Invalid token: %v", err))
		return Caller{}, false
	}
	return caller, true
}
