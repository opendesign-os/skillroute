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
				log.WarnContext(ctx, "failed to sync skill changes", "error", err)
			}
		}
	}
}

func Summarize(ctx context.Context, records *services.Records, router *services.Router, interval time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := records.Summarize(ctx, time.Now()); err != nil && ctx.Err() == nil {
			log.WarnContext(ctx, "failed to summarize route records", "error", err)
		}
		if err := router.Learn(ctx); err != nil && ctx.Err() == nil {
			log.WarnContext(ctx, "failed to update skill priors", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
