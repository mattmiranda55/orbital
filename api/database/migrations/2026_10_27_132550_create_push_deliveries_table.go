package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPushDeliveriesTable(ctx context.Context) error {
	return schema.Create(ctx, "push_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("push_subscription_id").Constrained().CascadeOnDelete()
		table.String("key")
		table.Timestamp("created_at")

		table.Unique("push_subscription_id", "key")
		table.Index("created_at")
	})
}
