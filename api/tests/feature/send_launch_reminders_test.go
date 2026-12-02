package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/queuetest"

	"app/jobs"
	"app/ll2"
	"app/models"
	"app/tests"
)

func TestAReminderGoesOutWhenALaunchEntersTheSubscribersWindow(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	queued := queuetest.New(client)
	sub := subscription(t, client, "https://push.test/a")
	net := now.Add(20*time.Minute + 30*time.Second)
	storedLaunch(t, client, "soon", "Go", net, true)

	client.Attempt(jobs.SendLaunchReminders{}).AssertSucceeded()

	queued.AssertPushedTimes[jobs.SendPush](1)
	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool {
		p := job.Job
		return *p.Kind == "reminder" &&
			p.Key == "soon:reminder:"+net.Format(time.RFC3339) &&
			p.Body == "Falcon 9 Block 5 launches in 20 minutes 30 seconds." &&
			*p.SubscriptionID == sub.ID && *p.ProviderID == 121 &&
			job.Queue == "push"
	})
}

func TestRemindersSkipLaunchesThatAreNotWorthIt(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	queued := queuetest.New(client)
	sub := subscription(t, client, "https://push.test/a")

	storedLaunch(t, client, "too-far", "Go", now.Add(45*time.Minute), true)
	storedLaunch(t, client, "hour-only", "Go", now.Add(10*time.Minute), true, func(l *ll2.Launch) {
		hour := "Hour"
		l.NetPrecision = &hour
	})
	storedLaunch(t, client, "on-hold", "Hold", now.Add(10*time.Minute), true)
	storedLaunch(t, client, "dropped", "Go", now.Add(10*time.Minute), false)
	storedLaunch(t, client, "gone", "Go", now.Add(-time.Minute), true)
	sent := storedLaunch(t, client, "sent", "Go", now.Add(10*time.Minute), true)
	if _, err := models.ClaimDelivery(client.Context(), sub.ID, "sent:reminder:"+sent.Data.V.Net); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.SendLaunchReminders{}).AssertSucceeded()

	queued.AssertNothingPushed()
}

func TestRemindersRespectEachSubscribersWindowAndPreferences(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	queued := queuetest.New(client)
	hourAhead := subscription(t, client, "https://push.test/hour", func(s *models.PushSubscription) { s.Preferences.V.Reminder = 60 })
	subscription(t, client, "https://push.test/ten", func(s *models.PushSubscription) { s.Preferences.V.Reminder = 10 })
	subscription(t, client, "https://push.test/off", func(s *models.PushSubscription) { s.Preferences.V.Reminder = 0 })
	subscription(t, client, "https://push.test/muted", func(s *models.PushSubscription) {
		s.Preferences.V.Reminder = 60
		s.Preferences.V.MutedProviders = []int64{121}
	})
	storedLaunch(t, client, "half-hour", "TBC", now.Add(30*time.Minute), true)

	client.Attempt(jobs.SendLaunchReminders{}).AssertSucceeded()

	queued.AssertPushedTimes[jobs.SendPush](1)
	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool { return *job.Job.SubscriptionID == hourAhead.ID })
}
