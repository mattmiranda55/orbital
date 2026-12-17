package jobs

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/humanize"
	"app/ll2"
	"app/models"
	"app/services"
)

// LL2 nudges far-future NETs constantly; only timing changes inside this window are worth a notification
const timingAlertWindow = 14 * 24 * time.Hour

var results = map[string]string{"Success": "Launch successful.", "Failure": "Launch failed.", "Partial Failure": "Launch was a partial failure.", "Payload Deployed": "Payload deployed."}

// SyncUpcomingLaunches reads page 1 only unless FullSweep, since page 1 alone can't tell which launches left the schedule.
type SyncUpcomingLaunches struct {
	FullSweep bool
}

type upcomingPage struct {
	Next    *string        `json:"next"`
	Results []ll2.Detailed `json:"results"`
}

func (SyncUpcomingLaunches) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{time.Minute, 5 * time.Minute},
		Timeout: 7 * time.Minute,
	}
}

func (j SyncUpcomingLaunches) Middleware() []queue.Middleware {
	name := "sync-upcoming-launches"
	if j.FullSweep {
		name += "-full"
	}

	return []queue.Middleware{WithoutOverlapping(name, 7*time.Minute)}
}

func (j SyncUpcomingLaunches) Handle(ctx context.Context) error {
	ll2Services := services.From(ctx)
	next := ll2Services.LL2BaseURL + "/launches/upcoming/?" + url.Values{
		"mode":    {"detailed"},
		"limit":   {"100"},
		"lsp__id": {ll2Services.LL2ProviderIDs},
	}.Encode()
	client := httpclient.AcceptJSON().Timeout(90 * time.Second).TotalTimeout(6 * time.Minute).EnsureSuccessful()
	var seen []string

	for {
		page, err := client.GetJSON[upcomingPage](ctx, next)
		if err != nil {
			return err
		}
		if err := assertDetailed(page.Results); err != nil {
			return err
		}

		ids := make([]string, len(page.Results))
		for i, launch := range page.Results {
			ids[i] = launch.ID
		}
		known, err := model.FindMany[models.Launch](ctx, ids)
		if err != nil {
			return err
		}
		existing := make(map[string]models.Launch, len(known))
		for _, launch := range known {
			existing[launch.ID] = launch
		}

		for _, launch := range page.Results {
			if err := j.store(ctx, launch, existing); err != nil {
				return err
			}
			seen = append(seen, launch.ID)
		}

		if !j.FullSweep || page.Next == nil {
			break
		}
		next = *page.Next
	}

	if j.FullSweep {
		_, err := model.Query[models.Launch]().WhereNotIn("id", seen).Update(ctx, db.Values{"in_schedule": false})
		if err != nil {
			return err
		}
	}

	return cache.Forget(ctx, models.UpcomingLaunchesCacheKey)
}

func (j SyncUpcomingLaunches) store(ctx context.Context, launch ll2.Detailed, existing map[string]models.Launch) error {
	trimmed, err := ll2.Trim(ctx, launch)
	if err != nil {
		return fmt.Errorf("could not trim LL2 launch %s (%s): %w", launch.ID, launch.Name, err)
	}
	net, err := time.Parse(time.RFC3339, launch.Net)
	if err != nil {
		return err
	}
	updated, err := time.Parse(time.RFC3339, launch.LastUpdated)
	if err != nil {
		return err
	}

	if known, ok := existing[launch.ID]; ok && !known.LL2UpdatedAt.Equal(updated) {
		changes, err := recordChanges(ctx, known, trimmed)
		if err != nil {
			return err
		}
		if err := notify(ctx, trimmed, changes); err != nil {
			return err
		}
	}

	_, _, err = model.UpdateOrCreate[models.Launch](ctx, db.Values{"id": launch.ID}, db.Values{
		"net":            net,
		"ll2_updated_at": updated,
		"in_schedule":    true,
		"data":           db.JSON[ll2.Launch]{V: trimmed},
	})

	return err
}

// assertDetailed guards the trimmer: normal-mode launches lack launcher_stage, timeline etc.
func assertDetailed(launches []ll2.Detailed) error {
	var other []string
	for _, launch := range launches {
		if launch.ResponseMode != "detailed" {
			other = append(other, fmt.Sprintf("%s (%s)", launch.ID, launch.ResponseMode))
		}
	}
	if len(other) > 0 {
		return fmt.Errorf("LL2 returned launches that are not in detailed mode: %s", strings.Join(other, ", "))
	}

	return nil
}

type change struct {
	old, new *string
}

func watched(launch ll2.Launch) map[string]*string {
	return map[string]*string{"net": &launch.Net, "net_precision": launch.NetPrecision, "status": &launch.Status.Name}
}

func recordChanges(ctx context.Context, launch models.Launch, trimmed ll2.Launch) (map[string]change, error) {
	before, after := watched(launch.Data.V), watched(trimmed)
	changes := map[string]change{}

	for _, field := range []string{"net", "net_precision", "status"} {
		oldValue, newValue := before[field], after[field]
		if (oldValue == nil) == (newValue == nil) && (oldValue == nil || *oldValue == *newValue) {
			continue
		}

		err := model.Create(ctx, &models.LaunchChange{LaunchID: launch.ID, Field: field, OldValue: oldValue, NewValue: newValue})
		if err != nil {
			return nil, err
		}
		changes[field] = change{oldValue, newValue}
	}

	return changes, nil
}

// notify words changes relatively ("slipped 2 hours") so the text reads right in every time zone.
func notify(ctx context.Context, trimmed ll2.Launch, changes map[string]change) error {
	id := trimmed.ID
	status := trimmed.Status.Abbrev
	push := func(kind, key, body string) error {
		_, err := queue.Dispatch(ctx, SendPush{
			Kind:       &kind,
			Key:        id + ":" + key,
			Title:      trimmed.Name,
			Body:       body,
			URL:        "/launch/" + id,
			Tag:        "launch-" + id,
			ProviderID: &trimmed.Provider.ID,
		})

		return err
	}

	_, statusChanged := changes["status"]

	// LL2 also snaps the NET to the real liftoff time here, which isn't a slip worth announcing
	if statusChanged && status == "In Flight" {
		return push("liftoff", "liftoff", "Liftoff! "+trimmed.Rocket+" is on its way.")
	}
	if result, ok := results[status]; statusChanged && ok {
		return push("result", "result:"+status, result)
	}

	net, err := trimmed.NetTime()
	if err != nil {
		return err
	}
	var parts []string

	if statusChanged {
		parts = append(parts, "Status: "+*changes["status"].new+".")
	}

	if !net.After(date.Now(ctx).Add(timingAlertWindow)) {
		if shift, ok := changes["net"]; ok {
			old, err := time.Parse(time.RFC3339, *shift.old)
			if err != nil {
				return err
			}
			if net.After(old) {
				parts = append(parts, "Slipped "+humanize.Between(old, net)+".")
			} else {
				parts = append(parts, "Moved "+humanize.Between(old, net)+" earlier.")
			}
		} else if precision, ok := changes["net_precision"]; ok {
			parts = append(parts, "Timing now accurate to the "+orEmpty(precision.new)+".")
		}
	}

	if len(parts) == 0 {
		return nil
	}

	return push("schedule", "schedule:"+status+"|"+trimmed.Net+"|"+orEmpty(trimmed.NetPrecision), strings.Join(parts, " "))
}

// orEmpty prints a missing value as PHP's string interpolation does.
func orEmpty(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
