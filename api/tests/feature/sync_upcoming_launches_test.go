package feature_test

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/models"
	"app/tests"
)

var syncNow = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

const upcomingURL = "ll2.test/2.3.0/launches/upcoming/*"

func syncClient(t *testing.T) (*laraveltest.Client, *queuetest.Fake) {
	client := tests.New(t)
	client.TravelTo(syncNow)

	return client, queuetest.New(client)
}

func TestTheFirstSyncStoresLaunchesWithoutNotifying(t *testing.T) {
	client, queued := syncClient(t)
	net := syncNow.Add(48 * time.Hour)
	ll2 := httpclienttest.New(client).
		Respond(upcomingURL, httpclienttest.JSON(page(nil, detailedLaunch("a", 1, net, syncNow, func(l map[string]any) {
			l["rocket"].(map[string]any)["launcher_stage"] = []any{map[string]any{
				"type":                   "Core",
				"launcher":               map[string]any{"serial_number": "B1080"},
				"launcher_flight_number": 12,
				"reused":                 true,
				"turn_around_time":       "P30DT2H",
				"previous_flight":        map[string]any{"name": "Falcon 9 Block 5 | Starlink 10-1"},
				"landing": map[string]any{
					"attempt":            true,
					"landing_location":   map[string]any{"name": "A Shortfall of Gravitas", "abbrev": "ASOG"},
					"type":               map[string]any{"abbrev": "ASDS"},
					"downrange_distance": 600,
					"description":        "Droneship landing",
				},
			}}
		})))).
		PreventStrayRequests()

	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertSucceeded()

	ll2.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "mode=detailed") && strings.Contains(req.URL, "limit=100") && strings.Contains(req.URL, "lsp__id=121%2C141")
	})
	queued.AssertNothingPushed()
	client.AssertDatabaseCount("launch_changes", 0)

	client.GetJSON("/api/launches").
		AssertOK().
		AssertJSON([]any{map[string]any{
			"id":       "a",
			"name":     "Starlink a",
			"rocket":   "Falcon 9 Block 5",
			"status":   map[string]any{"key": "go", "name": "Go for Launch", "abbrev": "Go"},
			"provider": map[string]any{"id": 121, "name": "SpaceX"},
			"booster": map[string]any{
				"serial_number":    "B1080",
				"turn_around_time": "1 month 2 days",
				"previous_flight":  "Starlink 10-1",
				"landing":          map[string]any{"location": "A Shortfall of Gravitas", "abbrev": "ASOG", "type": "ASDS"},
			},
			"pad":            map[string]any{"location": "Cape Canaveral SFS, FL, USA", "tz": "America/New_York", "lat": 28.56},
			"configuration":  map[string]any{"full_name": "Falcon 9 Block 5", "successful_launches": 400},
			"stats":          map[string]any{"pad_turnaround": "2 days 6 hours"},
			"image":          "https://img.test/launch.jpg",
			"net_precision":  "Minute",
			"mission":        map[string]any{"orbit": map[string]any{"abbrev": "LEO"}},
			"vid_urls":       []any{},
			"timeline":       []any{},
			"flightclub_url": nil,
		}}).
		AssertJSONPathWhere("0.provider.logo", func(logo string) bool { return strings.HasPrefix(logo, "/api/thumb?u=") })
}

func TestLiftoffIsAnnouncedOnce(t *testing.T) {
	client, queued := syncClient(t)
	net := syncNow.Add(-2 * time.Minute)
	storedLaunch(t, client, "a", "Go", net, true, func(l *storedData) { l.Status.Name = "Go for Launch" })
	httpclienttest.New(client).Respond(upcomingURL, httpclienttest.JSON(page(nil, detailedLaunch("a", 6, net.Add(time.Minute), syncNow))))

	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertSucceeded()

	queued.AssertPushedTimes[jobs.SendPush](1)
	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool {
		p := job.Job
		return *p.Kind == "liftoff" && p.Key == "a:liftoff" && p.Body == "Liftoff! Falcon 9 Block 5 is on its way." &&
			p.Title == "Starlink a" && p.URL == "/launch/a" && p.Tag == "launch-a" && *p.ProviderID == 121 && p.SubscriptionID == nil &&
			job.Queue == "push"
	})
	client.AssertDatabaseHas("launch_changes", db.Values{"launch_id": "a", "field": "status", "old_value": "Go for Launch", "new_value": "Launch in Flight"})
	client.AssertDatabaseHas("launch_changes", db.Values{"launch_id": "a", "field": "net"})
}

func TestAResultIsAnnounced(t *testing.T) {
	client, queued := syncClient(t)
	net := syncNow.Add(-time.Hour)
	storedLaunch(t, client, "a", "In Flight", net, true, func(l *storedData) { l.Status.Name = "Launch in Flight" })
	httpclienttest.New(client).Respond(upcomingURL, httpclienttest.JSON(page(nil, detailedLaunch("a", 7, net, syncNow))))

	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertSucceeded()

	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool {
		return *job.Job.Kind == "result" && job.Job.Key == "a:result:Partial Failure" && job.Job.Body == "Launch was a partial failure."
	})
}

func TestASlipInsideTheAlertWindowIsAnnounced(t *testing.T) {
	client, queued := syncClient(t)
	net := syncNow.Add(3 * 24 * time.Hour)
	storedLaunch(t, client, "a", "Go", net, true, func(l *storedData) { l.Status.Name = "Go for Launch" })
	slipped := net.Add(2*time.Hour + 5*time.Minute)
	httpclienttest.New(client).Respond(upcomingURL, httpclienttest.JSON(page(nil, detailedLaunch("a", 1, slipped, syncNow))))

	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertSucceeded()

	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool {
		return *job.Job.Kind == "schedule" &&
			job.Job.Key == "a:schedule:Go|"+slipped.Format(time.RFC3339)+"|Minute" &&
			job.Job.Body == "Slipped 2 hours 5 minutes."
	})
}

func TestAStatusChangeAndAnEarlierNetShareOneNotification(t *testing.T) {
	client, queued := syncClient(t)
	net := syncNow.Add(3 * 24 * time.Hour)
	storedLaunch(t, client, "a", "TBD", net, true, func(l *storedData) { l.Status.Name = "To Be Determined" })
	httpclienttest.New(client).Respond(upcomingURL, httpclienttest.JSON(page(nil, detailedLaunch("a", 1, net.Add(-24*time.Hour), syncNow))))

	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertSucceeded()

	queued.AssertPushedTimes[jobs.SendPush](1)
	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool {
		return job.Job.Body == "Status: Go for Launch. Moved 1 day earlier."
	})
}

func TestTimingChangesFarAheadAreRecordedButNotAnnounced(t *testing.T) {
	client, queued := syncClient(t)
	net := syncNow.Add(30 * 24 * time.Hour)
	storedLaunch(t, client, "a", "Go", net, true, func(l *storedData) { l.Status.Name = "Go for Launch" })
	httpclienttest.New(client).Respond(upcomingURL, httpclienttest.JSON(page(nil, detailedLaunch("a", 1, net.Add(time.Hour), syncNow))))

	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertSucceeded()

	queued.AssertNothingPushed()
	client.AssertDatabaseHas("launch_changes", db.Values{"launch_id": "a", "field": "net"})
}

func TestALaunchLL2HasNotTouchedIsLeftAlone(t *testing.T) {
	client, queued := syncClient(t)
	net := syncNow.Add(24 * time.Hour)
	storedLaunch(t, client, "a", "Go", net, true)
	// same last_updated as stored, so the changed NET is not compared
	httpclienttest.New(client).Respond(upcomingURL, httpclienttest.JSON(page(nil, detailedLaunch("a", 1, net.Add(time.Hour), net))))

	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertSucceeded()

	queued.AssertNothingPushed()
	client.AssertDatabaseCount("launch_changes", 0)
}

func TestAFullSweepFollowsEveryPageAndDropsLaunchesThatLeftTheSchedule(t *testing.T) {
	client, _ := syncClient(t)
	storedLaunch(t, client, "gone", "Go", syncNow.Add(time.Hour), true)
	httpclienttest.New(client).
		Respond("ll2.test/2.3.0/launches/upcoming/?page=2", httpclienttest.JSON(page(nil, detailedLaunch("b", 1, syncNow.Add(48*time.Hour), syncNow)))).
		Respond(upcomingURL, httpclienttest.JSON(page("https://ll2.test/2.3.0/launches/upcoming/?page=2", detailedLaunch("a", 1, syncNow.Add(24*time.Hour), syncNow)))).
		PreventStrayRequests()

	client.Attempt(jobs.SyncUpcomingLaunches{FullSweep: true}).AssertSucceeded()

	client.AssertDatabaseHas("launches", db.Values{"id": "a", "in_schedule": true})
	client.AssertDatabaseHas("launches", db.Values{"id": "b", "in_schedule": true})
	client.AssertDatabaseHas("launches", db.Values{"id": "gone", "in_schedule": false})
}

func TestPageOneAloneNeverDropsLaunches(t *testing.T) {
	client, _ := syncClient(t)
	storedLaunch(t, client, "elsewhere", "Go", syncNow.Add(time.Hour), true)
	ll2 := httpclienttest.New(client).
		Respond(upcomingURL, httpclienttest.JSON(page("https://ll2.test/2.3.0/launches/upcoming/?page=2", detailedLaunch("a", 1, syncNow.Add(24*time.Hour), syncNow))))

	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertSucceeded()

	ll2.AssertSentCount(1)
	client.AssertDatabaseHas("launches", db.Values{"id": "elsewhere", "in_schedule": true})
}

func TestTheSyncRefreshesTheCachedUpcomingList(t *testing.T) {
	client, _ := syncClient(t)
	httpclienttest.New(client).Respond(upcomingURL, httpclienttest.JSON(page(nil, detailedLaunch("a", 1, syncNow.Add(time.Hour), syncNow))))

	client.GetJSON("/api/launches").AssertOK().AssertJSONCount("", 0)
	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertSucceeded()

	client.GetJSON("/api/launches").AssertOK().AssertJSONCount("", 1)
}

func TestAPayloadDeployedLaunchIsStoredAsGo(t *testing.T) {
	client, _ := syncClient(t)
	httpclienttest.New(client).Respond(upcomingURL, httpclienttest.JSON(page(nil, detailedLaunch("a", 9, syncNow.Add(-time.Hour), syncNow))))

	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertSucceeded()

	launch, err := model.Find[models.Launch](client.Context(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if status := launch.Data.V.Status; status.Key != "go" || status.Abbrev != "Payload Deployed" {
		t.Errorf("status = %+v", status)
	}
}

func TestAnUnknownStatusFailsTheSync(t *testing.T) {
	client, _ := syncClient(t)
	httpclienttest.New(client).Respond(upcomingURL, httpclienttest.JSON(page(nil, detailedLaunch("a", 99, syncNow.Add(time.Hour), syncNow))))

	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertFailed()

	if _, err := model.Find[models.Launch](client.Context(), "a"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("the launch was stored: %v", err)
	}
}

func TestALaunchNotInDetailedModeFailsTheSync(t *testing.T) {
	client, _ := syncClient(t)
	httpclienttest.New(client).Respond(upcomingURL, httpclienttest.JSON(page(nil, detailedLaunch("a", 1, syncNow.Add(time.Hour), syncNow, func(l map[string]any) {
		l["response_mode"] = "normal"
	}))))

	client.Attempt(jobs.SyncUpcomingLaunches{}).AssertFailed()

	client.AssertDatabaseEmpty("launches")
}
