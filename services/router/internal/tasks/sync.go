package tasks

import (
	"context"
	"log/slog"
	"time"

	"github.com/opendesign-os/skillroute/services/router/internal/services"
)

func Sync(ctx context.Context, router *services.Router, interval time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := router.Sync(ctx); err != nil && ctx.Err() == nil {
				log.WarnContext(ctx, "同步技能变化失败", "error", err)
			}
		}
	}
}

func Summarize(ctx context.Context, records *services.Records, router *services.Router, interval time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := records.Summarize(ctx, time.Now()); err != nil && ctx.Err() == nil {
			log.WarnContext(ctx, "汇总运行记录失败", "error", err)
		}
		if err := router.Learn(ctx); err != nil && ctx.Err() == nil {
			log.WarnContext(ctx, "更新单技能先验失败", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
