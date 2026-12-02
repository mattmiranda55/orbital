package commands

import (
	"context"
	"encoding/json"
	"flag"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/console"
	"go.laravel.com/storage"

	"app/jobs"
	"app/ll2"
	"app/models"
	"app/thumbs"
)

type PruneThumbs struct {
	days int
}

func (*PruneThumbs) Name() string { return "thumbs:prune" }
func (*PruneThumbs) Description() string {
	return "Delete cached thumbnails older than --days; anything still linked is re-fetched on its next request"
}

func (p *PruneThumbs) Flags(flags *flag.FlagSet) {
	flags.IntVar(&p.days, "days", 60, "Delete thumbnails cached more than this many `days` ago")
}

func (p *PruneThumbs) Run(ctx context.Context, c *console.Console) error {
	cutoff := date.Now(ctx).AddDate(0, 0, -p.days)
	deleted := 0

	for path, err := range storage.Files(ctx, "thumbs") {
		if err != nil {
			return err
		}
		modified, err := storage.LastModified(ctx, path)
		if err != nil {
			return err
		}
		if !modified.Before(cutoff) {
			continue
		}
		if err := storage.Delete(ctx, path); err != nil {
			return err
		}
		deleted++
	}

	c.Successf("Deleted %d cached thumbnails", deleted)

	return nil
}

// ResignThumbs swaps the PHP app's signed thumbnail links for ours, including on past launches that never sync again.
type ResignThumbs struct{}

func (*ResignThumbs) Name() string { return "thumbs:resign" }
func (*ResignThumbs) Description() string {
	return "Re-sign the thumbnail links stored in launches and the news snapshot"
}

func (*ResignThumbs) Run(ctx context.Context, c *console.Console) error {
	launches, err := model.Query[models.Launch]().Get(ctx)
	if err != nil {
		return err
	}
	for _, launch := range launches {
		data := launch.Data.V
		if data.Provider.Logo, err = thumbs.Resign(ctx, data.Provider.Logo); err != nil {
			return err
		}
		if err := model.Update(ctx, &launch, db.Values{"data": db.JSON[ll2.Launch]{V: data}}); err != nil {
			return err
		}
	}
	if err := cache.Forget(ctx, models.UpcomingLaunchesCacheKey); err != nil {
		return err
	}
	c.Successf("Re-signed %d launches", len(launches))

	snapshot, err := model.Find[models.Snapshot](ctx, "news")
	if err != nil {
		return err
	}
	var news []jobs.NewsArticle
	if err := json.Unmarshal(snapshot.Data.V, &news); err != nil {
		return err
	}
	for i := range news {
		if news[i].Image, err = thumbs.Resign(ctx, news[i].Image); err != nil {
			return err
		}
		if news[i].Thumb, err = thumbs.Resign(ctx, news[i].Thumb); err != nil {
			return err
		}
	}
	if err := models.PutSnapshot(ctx, "news", news); err != nil {
		return err
	}
	c.Successf("Re-signed %d news articles", len(news))

	return nil
}
