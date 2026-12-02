package jobs

import (
	"context"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
	"app/thumbs"
)

type SyncNews struct{}

type article struct {
	ID          any     `json:"id"`
	Title       any     `json:"title"`
	URL         any     `json:"url"`
	NewsSite    any     `json:"news_site"`
	Summary     any     `json:"summary"`
	PublishedAt any     `json:"published_at"`
	Featured    any     `json:"featured"`
	ImageURL    *string `json:"image_url"`
	Launches    []struct {
		LaunchID string `json:"launch_id"`
	} `json:"launches"`
}

type NewsArticle struct {
	ID          any      `json:"id"`
	Title       any      `json:"title"`
	URL         any      `json:"url"`
	NewsSite    any      `json:"news_site"`
	Summary     any      `json:"summary"`
	PublishedAt any      `json:"published_at"`
	Featured    any      `json:"featured"`
	Image       *string  `json:"image"`
	Thumb       *string  `json:"thumb"`
	Launches    []string `json:"launches"`
}

func (SyncNews) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{time.Minute, 5 * time.Minute},
		Timeout: 2 * time.Minute,
	}
}

func (SyncNews) Middleware() []queue.Middleware {
	return []queue.Middleware{WithoutOverlapping("sync-news", 2*time.Minute)}
}

func (SyncNews) Handle(ctx context.Context) error {
	page, err := httpclient.AcceptJSON().
		Timeout(30*time.Second).
		EnsureSuccessful().
		GetJSON[struct {
			Results []article `json:"results"`
		}](ctx, services.From(ctx).SNAPIBaseURL+"/articles/?limit=50")
	if err != nil {
		return err
	}

	news := make([]NewsArticle, len(page.Results))
	for i, a := range page.Results {
		launches := make([]string, len(a.Launches))
		for k, launch := range a.Launches {
			launches[k] = launch.LaunchID
		}

		news[i] = NewsArticle{
			ID:          a.ID,
			Title:       a.Title,
			URL:         a.URL,
			NewsSite:    a.NewsSite,
			Summary:     a.Summary,
			PublishedAt: a.PublishedAt,
			Featured:    a.Featured,
			// image: lead card across the full width; thumb: 72 px list tile, both at 2x
			Image:      thumbs.URL(ctx, a.ImageURL, 800),
			Thumb:       thumbs.URL(ctx, a.ImageURL, 160),
			Launches:    launches,
		}
	}

	return models.PutSnapshot(ctx, "news", news)
}
