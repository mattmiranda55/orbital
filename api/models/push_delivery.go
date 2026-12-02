package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// ClaimDelivery records that subscription is getting key, and reports false when it already has, however many syncs or retries see it.
func ClaimDelivery(ctx context.Context, subscriptionID int64, key string) (bool, error) {
	result, err := db.Exec(ctx,
		"insert into push_deliveries (push_subscription_id, key, created_at) values (?, ?, ?) on conflict (push_subscription_id, key) do nothing",
		subscriptionID, key, date.Now(ctx).UTC(),
	)
	if err != nil {
		return false, err
	}
	claimed, err := result.RowsAffected()

	return claimed == 1, err
}

// ReleaseDelivery drops a claim so the job's retry sends it again.
func ReleaseDelivery(ctx context.Context, subscriptionID int64, key string) error {
	_, err := db.Table("push_deliveries").WhereEq("push_subscription_id", subscriptionID).WhereEq("key", key).Delete(ctx)

	return err
}

func HasDelivery(ctx context.Context, subscriptionID int64, key string) (bool, error) {
	return db.Table("push_deliveries").WhereEq("push_subscription_id", subscriptionID).WhereEq("key", key).Exists(ctx)
}

func PruneDeliveries(ctx context.Context, olderThan time.Duration) error {
	_, err := db.Table("push_deliveries").WhereLt("created_at", date.Now(ctx).Add(-olderThan).UTC()).Delete(ctx)

	return err
}
