package iam

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

type Guard struct {
	module   *Module
	resource string
	document string
}

func metadata(resource string) string {
	parsed, err := url.Parse(resource)
	if err != nil || parsed.Host == "" {
		return resource + MetadataPath
	}
	return parsed.Scheme + "://" + parsed.Host + MetadataPath + strings.TrimSuffix(parsed.Path, "/")
}

func (m *Module) Protect(resource string) *Guard {
	return &Guard{module: m, resource: resource, document: metadata(resource)}
}

func (g *Guard) Location() string {
	return g.document
}

func (g *Guard) Metadata() http.Handler {
	scopes := []string{}
	for _, scope := range g.module.Registry().Scopes {
		scopes = append(scopes, scope.Name)
	}
	return auth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{Resource: g.resource, AuthorizationServers: []string{g.module.issuer}, BearerMethodsSupported: []string{"header"}, ScopesSupported: scopes})
}

func (g *Guard) Secure(api huma.API) huma.API {
	secured := huma.NewGroup(api)
	secured.UseSimpleModifier(func(operation *huma.Operation) { operation.Security = []map[string][]string{{"bearer": {}}} })
	secured.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		request, writer := humago.Unwrap(ctx)
		if caller, ok := g.authenticate(writer, request); ok {
			next(huma.WithContext(ctx, NewContext(ctx.Context(), caller)))
		}
	})
	return secured
}

func (g *Guard) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if caller, ok := g.authenticate(writer, request); ok {
			next.ServeHTTP(writer, request.WithContext(NewContext(request.Context(), caller)))
		}
	})
}

func (g *Guard) Demand(permission string, log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		ctx := request.Context()
		caller := FromContext(ctx)
		decision, err := g.module.Decide(ctx, caller, permission)
		if err == nil && !decision.Capped {
			next.ServeHTTP(writer, request)
			return
		}
		if err == nil {
			err = g.Forbidden(ctx, caller, permission, Target{Personal: true, Owner: caller.MemberID()}, problem.Forbidden("Permission %s is required", permission))
		}
		var headered huma.HeadersError
		if errors.As(err, &headered) {
			for name, values := range headered.GetHeaders() {
				writer.Header()[name] = values
			}
		}
		var failure *problem.ErrorModel
		if !errors.As(err, &failure) {
			log.ErrorContext(ctx, "request failed", "error", err)
			failure = problem.Fail(http.StatusInternalServerError, "Internal error; see the service logs")
		}
		rest.Refuse(writer, request, failure)
	})
}

func (g *Guard) Forbidden(ctx context.Context, caller Caller, permission string, target Target, err error) error {
	return g.module.Challenge(ctx, caller, permission, target, err, g.document)
}

func (g *Guard) authenticate(writer http.ResponseWriter, request *http.Request) (Caller, bool) {
	challenge := fmt.Sprintf("Bearer resource_metadata=%q", g.document)
	scheme, token, _ := strings.Cut(strings.TrimSpace(request.Header.Get("Authorization")), " ")
	if token = strings.TrimSpace(token); !strings.EqualFold(scheme, "Bearer") || token == "" {
		writer.Header().Set("WWW-Authenticate", challenge)
		rest.Refuse(writer, request, problem.Unauthorized("Bearer token required"))
		return Caller{}, false
	}
	caller, err := g.module.Authenticate(request.Context(), token, Address(request))
	if err != nil {
		writer.Header().Set("WWW-Authenticate", challenge+`, error="invalid_token"`)
		rest.Refuse(writer, request, problem.Unauthorized("Invalid token: %v", err))
		return Caller{}, false
	}
	return caller, true
}
