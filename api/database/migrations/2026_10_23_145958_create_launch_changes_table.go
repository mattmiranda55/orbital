package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLaunchChangesTable(ctx context.Context) error {
	return schema.Create(ctx, "launch_changes", func(table *schema.Blueprint) {
		table.ID()
		table.String("launch_id")
		table.String("field")
		table.Text("old_value").Nullable()
		table.Text("new_value").Nullable()
		table.Timestamps()

		table.Foreign("launch_id").References("launches").CascadeOnDelete()
	})
}
