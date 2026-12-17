package api

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/services"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

const scheme = "session"

var cookies = []string{"__Secure-better-auth.session_token", "better-auth.session_token"}

type session struct {
	token   string
	address string
}

type sessionKey struct{}

func (h *handlers) session(api huma.API) huma.API {
	components := api.OpenAPI().Components
	if components.SecuritySchemes == nil {
		components.SecuritySchemes = map[string]*huma.SecurityScheme{}
	}
	components.SecuritySchemes[scheme] = &huma.SecurityScheme{Type: "apiKey", In: "cookie", Name: cookies[1], Description: "Session cookie of the login service; over HTTPS its name has the __Secure- prefix. Requests other than GET must come from the service's own origin."}
	group := huma.NewGroup(api)
	group.UseSimpleModifier(func(operation *huma.Operation) { operation.Security = []map[string][]string{{scheme: {}}} })
	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		request, writer := humago.Unwrap(ctx)
		token, failure := h.token(request)
		if failure != nil {
			rest.Refuse(writer, request, failure)
			return
		}
		next(huma.WithContext(ctx, context.WithValue(ctx.Context(), sessionKey{}, session{token: token, address: services.Address(request)})))
	})
	return group
}

func (h *handlers) token(request *http.Request) (string, *problem.ErrorModel) {
	origin := request.Header.Get("Origin")
	if origin != h.services.Origin() && (origin != "" || request.Method != http.MethodGet) {
		return "", problem.Forbidden("Requests from origin %q are not accepted", origin)
	}
	for _, name := range cookies {
		if cookie, err := request.Cookie(name); err == nil {
			if value, err := url.QueryUnescape(cookie.Value); err == nil && value != "" {
				token, _, _ := strings.Cut(value, ".")
				return token, nil
			}
		}
	}
	return "", problem.Unauthorized("Sign in to the login service first")
}

func (h *handlers) account(ctx context.Context) (models.Account, string, error) {
	current, _ := ctx.Value(sessionKey{}).(session)
	account, err := h.services.Session(ctx, current.token)
	return account, current.address, err
}
