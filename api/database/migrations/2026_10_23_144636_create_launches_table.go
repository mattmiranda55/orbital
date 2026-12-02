package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLaunchesTable(ctx context.Context) error {
	return schema.Create(ctx, "launches", func(table *schema.Blueprint) {
		table.String("id").Primary()
		table.Timestamp("net")
		table.Timestamp("ll2_updated_at")
		table.Boolean("in_schedule").Default(true)
		table.JSONB("data")
		table.Timestamps()

		table.Index("in_schedule", "net")
	})
}
