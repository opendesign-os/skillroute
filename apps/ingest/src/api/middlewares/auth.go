package middlewares

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/apps/ingest/src/api/dependencies"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
)

func Authenticate(api huma.API, local *entities.Caller, verifier dependencies.Verifier) func(huma.Context, func(huma.Context)) {
	identify := func(ctx context.Context, header string) (entities.Caller, error) {
		if local != nil {
			return *local, nil
		}
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || strings.TrimSpace(token) == "" {
			return entities.Caller{}, errors.New("需要 Bearer 令牌")
		}
		if verifier == nil {
			return entities.Caller{}, errors.New("没有配置身份提供方")
		}
		return verifier.Verify(ctx, strings.TrimSpace(token))
	}
	return func(ctx huma.Context, next func(huma.Context)) {
		caller, err := identify(ctx.Context(), ctx.Header("Authorization"))
		if err != nil {
			ctx.SetHeader("WWW-Authenticate", `Bearer realm="skillroute"`)
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, err.Error())
			return
		}
		next(huma.WithContext(ctx, dependencies.WithCaller(ctx.Context(), caller)))
	}
}
