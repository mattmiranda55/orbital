package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/queue"
)

// The PHP app's queue tables have a different shape, and nothing in them carries over...
func replaceQueueTables(ctx context.Context) error {
	for _, table := range []string{"job_batch_jobs", "job_batches", "failed_jobs", "jobs"} {
		if _, err := db.Exec(ctx, "drop table if exists "+table); err != nil {
			return err
		}
	}

	return queue.CreateTables(ctx)
}
