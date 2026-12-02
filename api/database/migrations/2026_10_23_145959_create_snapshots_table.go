package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSnapshotsTable(ctx context.Context) error {
	return schema.Create(ctx, "snapshots", func(table *schema.Blueprint) {
		table.String("key").Primary()
		table.JSONB("data")
		table.Timestamps()
	})
}
