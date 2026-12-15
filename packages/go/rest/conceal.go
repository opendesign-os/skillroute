package rest

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/packages/go/problem"
)

func conceal(log *slog.Logger) huma.Transformer {
	return func(ctx huma.Context, _ string, value any) (any, error) {
		failure, ok := value.(*problem.ErrorModel)
		if !ok || failure.Status < http.StatusInternalServerError || failure.Detail != "unexpected error occurred" {
			return value, nil
		}
		reasons := make([]string, len(failure.Errors))
		for i, detail := range failure.Errors {
			reasons[i] = detail.Message
		}
		log.ErrorContext(ctx.Context(), "request failed", "operation", ctx.Operation().OperationID, "error", strings.Join(reasons, "; "))
		return problem.Fail(failure.Status, "Internal error; see the service logs"), nil
	}
}
