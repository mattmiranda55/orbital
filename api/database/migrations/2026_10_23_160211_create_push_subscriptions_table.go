package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPushSubscriptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "push_subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.Text("endpoint").Unique()
		table.String("public_key")
		table.String("auth_token")
		table.String("content_encoding")
		table.JSONB("preferences").Default(`{"reminder":0,"liftoff":true,"result":true,"schedule":true,"docking":true,"muted_providers":[],"quiet":{"enabled":false,"start":"22:00","end":"07:00"}}`)
		table.String("timezone")
		table.Timestamps()
	})
}
