package models

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Snapshot is the latest trimmed copy of a single-document feed: station, news, tle.
type Snapshot struct {
	ID        string                      `json:"key" db:"key"`
	Data      db.JSON[json.RawMessage]    `json:"data"`
	CreatedAt *time.Time                  `json:"created_at"`
	UpdatedAt *time.Time                  `json:"updated_at"`
}

func SnapshotCacheKey(key string) string {
	return "api.snapshot." + key
}

func PutSnapshot(ctx context.Context, key string, data any) error {
	encoded, err := json.Marshal(data)
	if err != nil {
		return err
	}

	if _, _, err := model.UpdateOrCreate[Snapshot](ctx, db.Values{"key": key}, db.Values{"data": db.JSON[json.RawMessage]{V: encoded}}); err != nil {
		return err
	}

	return cache.Forget(ctx, SnapshotCacheKey(key))
}
