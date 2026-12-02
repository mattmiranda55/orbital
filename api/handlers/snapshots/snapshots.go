package snapshots

import (
	"context"
	"encoding/json"

	"go.laravel.com/cache"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Show serves one snapshot, with the key fixed by the route.
func Show(key string) web.Handler {
	return func(r *web.Request) *web.Response {
		data, err := cache.Remember(r, models.SnapshotCacheKey(key), models.CacheForever, func(ctx context.Context) (json.RawMessage, error) {
			snapshot, err := model.Find[models.Snapshot](ctx, key)
			if err != nil {
				return nil, err
			}

			return snapshot.Data.V, nil
		})
		if err != nil {
			return web.Fail(err)
		}

		return web.JSON(data)
	}
}
