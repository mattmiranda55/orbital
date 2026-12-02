package migrations

import "go.laravel.com/db"

// The app tables keep the names the PHP app recorded in the shared migrations table, so an existing database skips them...
var All = []db.Migration{
	{Name: "2026_10_23_144636_create_launches_table", Run: createLaunchesTable},
	{Name: "2026_10_23_145958_create_launch_changes_table", Run: createLaunchChangesTable},
	{Name: "2026_10_23_145959_create_snapshots_table", Run: createSnapshotsTable},
	{Name: "2026_10_23_160211_create_push_subscriptions_table", Run: createPushSubscriptionsTable},
	{Name: "2026_10_27_132550_create_push_deliveries_table", Run: createPushDeliveriesTable},
	{Name: "2026_12_02_000000_replace_queue_tables", Run: replaceQueueTables},
}
