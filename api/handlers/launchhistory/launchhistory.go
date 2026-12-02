package launchhistory

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/ll2"
	"app/models"
)

const limit = 50

func Index(r *web.Request) *web.Response {
	rows, err := model.Query[models.Launch]().
		WhereLe("net", date.Now(r).UTC()).
		OrderByDesc("net").
		Limit(limit * 2).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	finished := []ll2.Launch{}
	for _, row := range rows {
		done, err := row.Data.V.IsFinished(r)
		if err != nil {
			return web.Fail(err)
		}
		if done {
			finished = append(finished, row.Data.V)
		}
		if len(finished) == limit {
			break
		}
	}

	return web.JSON(finished)
}
