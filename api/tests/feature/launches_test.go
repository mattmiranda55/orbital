package feature_test

import (
	"testing"
	"time"

	"app/ll2"
	"app/tests"
)

func TestUpcomingLaunchesListsScheduledLaunchesInNetOrder(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)

	storedLaunch(t, client, "later", "Go", now.Add(2*time.Hour), true)
	storedLaunch(t, client, "sooner", "TBC", now.Add(time.Hour), true)
	storedLaunch(t, client, "dropped", "Go", now.Add(30*time.Minute), false)
	storedLaunch(t, client, "landed", "Success", now.Add(-time.Hour), true)

	client.GetJSON("/api/launches").
		AssertOK().
		AssertJSONCount("", 2).
		AssertJSONPath("0.id", "sooner").
		AssertJSONPath("1.id", "later").
		AssertJSONPathWhere("0.vid_urls", func(urls []any) bool { return urls != nil && len(urls) == 0 })
}

func TestUpcomingLaunchesDropsAFlightAnHourAfterLiftoff(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)

	storedLaunch(t, client, "flying", "In Flight", now.Add(-30*time.Minute), true)

	client.GetJSON("/api/launches").AssertOK().AssertJSONPath("0.id", "flying")

	client.TravelTo(now.Add(31 * time.Minute))

	client.GetJSON("/api/launches").AssertOK().AssertJSONCount("", 0)
}

func TestLaunchHistoryListsFinishedLaunchesNewestFirst(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)

	storedLaunch(t, client, "failed", "Failure", now.AddDate(0, 0, -3), false)
	storedLaunch(t, client, "succeeded", "Success", now.AddDate(0, 0, -1), false)
	storedLaunch(t, client, "flew", "In Flight", now.Add(-2*time.Hour), true)
	storedLaunch(t, client, "flying", "In Flight", now.Add(-30*time.Minute), true)
	storedLaunch(t, client, "upcoming", "Go", now.Add(time.Hour), true)

	client.GetJSON("/api/launches/history").
		AssertOK().
		AssertJSONCount("", 3).
		AssertJSONPath("0.id", "flew").
		AssertJSONPath("1.id", "succeeded").
		AssertJSONPath("2.id", "failed")
}

func TestLaunchHistoryIsEmptyWithoutFinishedLaunches(t *testing.T) {
	client := tests.New(t)

	storedLaunch(t, client, "upcoming", "Go", client.Now().Add(time.Hour), true, func(l *ll2.Launch) {
		l.Status.Key = "go"
	})

	client.GetJSON("/api/launches/history").AssertOK().AssertExactJSON([]any{})
}
