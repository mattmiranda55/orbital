package launches

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/ll2"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	scheduled, err := cache.Remember(r, models.UpcomingLaunchesCacheKey, models.CacheForever, func(ctx context.Context) ([]ll2.Launch, error) {
		rows, err := model.Query[models.Launch]().WhereEq("in_schedule", true).OrderBy("net").Get(ctx)
		if err != nil {
			return nil, err
		}

		launches := make([]ll2.Launch, len(rows))
		for i, row := range rows {
			launches[i] = row.Data.V
		}

		return launches, nil
	})
	if err != nil {
		return web.Fail(err)
	}

	// filtered per request, not cached: a launch finishes by the clock as well as by a sync...
	upcoming := []ll2.Launch{}
	for _, launch := range scheduled {
		finished, err := launch.IsFinished(r)
		if err != nil {
			return web.Fail(err)
		}
		if !finished {
			upcoming = append(upcoming, launch)
		}
	}

	return web.JSON(upcoming)
}
