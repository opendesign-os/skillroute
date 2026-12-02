package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/domain"
)

func Authenticate(api huma.API, local *domain.Caller, verifier Verifier) func(huma.Context, func(huma.Context)) {
	identify := func(ctx context.Context, header string) (domain.Caller, error) {
		if local != nil {
			return *local, nil
		}
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || strings.TrimSpace(token) == "" {
			return domain.Caller{}, errors.New("需要 Bearer 令牌")
		}
		if verifier == nil {
			return domain.Caller{}, errors.New("没有配置身份提供方")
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
		next(huma.WithContext(ctx, WithCaller(ctx.Context(), caller)))
	}
}
