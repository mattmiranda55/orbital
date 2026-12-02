package jobs

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/queue"
)

// WithoutOverlapping skips a run while another run of the same name holds the lock; the schedule's own WithoutOverlapping only covers the dispatch.
func WithoutOverlapping(name string, ttl time.Duration) queue.Middleware {
	return func(ctx context.Context, next func(ctx context.Context) error) error {
		acquired, err := cache.Lock(ctx, "jobs.overlap."+name, ttl).Run(ctx, next)
		if !acquired && err == nil {
			slog.InfoContext(ctx, "skipped, the previous run is still going", "lock", name)
		}

		return err
	}
}
