package middlewares

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

func Conceal(log *slog.Logger) huma.Transformer {
	return func(ctx huma.Context, _ string, v any) (any, error) {
		failure, ok := v.(*huma.ErrorModel)
		if !ok || failure.Status < http.StatusInternalServerError || failure.Detail != "unexpected error occurred" {
			return v, nil
		}
		messages := make([]string, len(failure.Errors))
		for i, detail := range failure.Errors {
			messages[i] = detail.Message
		}
		log.ErrorContext(ctx.Context(), "请求失败", "operation", ctx.Operation().OperationID, "error", strings.Join(messages, "; "))
		return &huma.ErrorModel{Title: failure.Title, Status: failure.Status, Detail: "内部错误，详见服务日志"}, nil
	}
}
