package access

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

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
	secured.UseSimpleModifier(func(op *huma.Operation) { op.Security = []map[string][]string{{"bearer": {}}} })
	secured.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		caller, err := identify(ctx.Context(), verifier, ctx.Header("Authorization"))
		if err != nil {
			ctx.SetHeader("WWW-Authenticate", challenge)
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, err.Error())
			return
		}
		next(huma.WithContext(ctx, NewContext(ctx.Context(), caller)))
	})
	return secured
}

func Require(verifier *Verifier, challenge string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caller, err := identify(r.Context(), verifier, r.Header.Get("Authorization"))
		if err != nil {
			w.Header().Set("WWW-Authenticate", challenge)
			rest.Refuse(w, http.StatusUnauthorized, err.Error())
			return
		}
		next.ServeHTTP(w, r.WithContext(NewContext(r.Context(), caller)))
	})
}

func identify(ctx context.Context, verifier *Verifier, header string) (Caller, error) {
	token, ok := strings.CutPrefix(header, "Bearer ")
	if token = strings.TrimSpace(token); !ok || token == "" {
		return Caller{}, errors.New("需要 Bearer 令牌")
	}
	return verifier.Verify(ctx, token)
}
