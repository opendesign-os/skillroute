package api

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
)

func Conceal(log *slog.Logger) huma.Transformer {
	return func(ctx huma.Context, _ string, v any) (any, error) {
		failure, ok := v.(*models.ErrorModel)
		if !ok || failure.Status < http.StatusInternalServerError || failure.Detail != "unexpected error occurred" {
			return v, nil
		}
		reasons := make([]string, len(failure.Errors))
		for i, detail := range failure.Errors {
			reasons[i] = detail.Message
		}
		log.ErrorContext(ctx.Context(), "请求失败", "operation", ctx.Operation().OperationID, "error", strings.Join(reasons, "; "))
		return &models.ErrorModel{Title: failure.Title, Status: failure.Status, Detail: "内部错误，详见服务日志"}, nil
	}
}
