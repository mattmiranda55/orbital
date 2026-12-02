package jobs

import (
	"context"
	"errors"
	"net/url"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
)

const issCatalogNumber = "25544"

// the OMM fields satellite.js json2satrec reads; the app propagates the position itself
var elements = []string{
	"OBJECT_NAME", "OBJECT_ID", "EPOCH", "MEAN_MOTION", "ECCENTRICITY", "INCLINATION", "RA_OF_ASC_NODE",
	"ARG_OF_PERICENTER", "MEAN_ANOMALY", "NORAD_CAT_ID", "ELEMENT_SET_NO", "REV_AT_EPOCH", "BSTAR",
	"MEAN_MOTION_DOT", "MEAN_MOTION_DDOT",
}

type SyncTle struct{}

func (SyncTle) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{10 * time.Minute, 30 * time.Minute},
		Timeout: 2 * time.Minute,
	}
}

func (SyncTle) Middleware() []queue.Middleware {
	return []queue.Middleware{WithoutOverlapping("sync-tle", 2*time.Minute)}
}

func (SyncTle) Handle(ctx context.Context) error {
	found, err := httpclient.AcceptJSON().
		Timeout(30*time.Second).
		EnsureSuccessful().
		GetJSON[[]map[string]any](ctx, services.From(ctx).CelesTrakGPURL+"?"+url.Values{"CATNR": {issCatalogNumber}, "FORMAT": {"json"}}.Encode())
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return errors.New("CelesTrak returned no elements for the ISS")
	}

	tle := map[string]any{}
	for _, name := range elements {
		if value, ok := found[0][name]; ok {
			tle[name] = value
		}
	}

	return models.PutSnapshot(ctx, "tle", tle)
}
