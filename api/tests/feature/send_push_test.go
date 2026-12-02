package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/jobs"
	"app/models"
	"app/tests"
)

func pushClient(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	client := tests.New(t)
	useRealVAPIDKeys(t, client)

	push := httpclienttest.New(client).
		Respond("push.test/gone", httpclienttest.Status(410)).
		Respond("push.test/broken", httpclienttest.Text("upstream exploded").WithStatus(500)).
		Respond("push.test/*", httpclienttest.Status(201)).
		PreventStrayRequests()

	return client, push
}

func liftoff(providerID int64) jobs.SendPush {
	kind := "liftoff"

	return jobs.SendPush{
		Kind:       &kind,
		Key:        "a:liftoff",
		Title:      "Starlink a",
		Body:       "Liftoff! Falcon 9 Block 5 is on its way.",
		URL:        "/launch/a",
		Tag:        "launch-a",
		ProviderID: &providerID,
	}
}

func TestAPushIsDeliveredToEachSubscriptionOnlyOnce(t *testing.T) {
	client, push := pushClient(t)
	first := subscription(t, client, "https://push.test/a")
	subscription(t, client, "https://push.test/b")

	client.Attempt(liftoff(121)).AssertSucceeded()
	client.Attempt(liftoff(121)).AssertSucceeded()

	push.AssertSentCount(2)
	push.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://push.test/a" &&
			req.HasHeader("Content-Encoding", "aes128gcm") &&
			req.HasHeader("TTL", "21600") &&
			len(req.Body) > 0 &&
			req.Header.Get("Authorization") != ""
	})
	client.AssertDatabaseHas("push_deliveries", db.Values{"push_subscription_id": first.ID, "key": "a:liftoff"})
	client.AssertDatabaseCount("push_deliveries", 2)
}

func TestAGoneSubscriptionIsDeleted(t *testing.T) {
	client, _ := pushClient(t)
	subscription(t, client, "https://push.test/gone")
	subscription(t, client, "https://push.test/a")

	client.Attempt(liftoff(121)).AssertSucceeded()

	client.AssertDatabaseMissing("push_subscriptions", db.Values{"endpoint": "https://push.test/gone"})
	client.AssertDatabaseHas("push_subscriptions", db.Values{"endpoint": "https://push.test/a"})
}

func TestAFailedPushReleasesItsClaimSoTheRetrySendsIt(t *testing.T) {
	client, push := pushClient(t)
	broken := subscription(t, client, "https://push.test/broken")
	subscription(t, client, "https://push.test/a")

	client.Attempt(liftoff(121)).AssertFailed()

	client.AssertDatabaseMissing("push_deliveries", db.Values{"push_subscription_id": broken.ID})
	client.AssertDatabaseCount("push_deliveries", 1)

	client.Attempt(liftoff(121)).AssertFailed()

	push.AssertSentCount(3)
}

func TestPreferencesDecideWhoGetsAPush(t *testing.T) {
	client, push := pushClient(t)
	client.TravelTo(time.Date(2026, 12, 2, 23, 30, 0, 0, time.UTC))
	subscription(t, client, "https://push.test/wants")
	subscription(t, client, "https://push.test/no-liftoff", func(s *models.PushSubscription) {
		s.Preferences.V.Liftoff = false
	})
	subscription(t, client, "https://push.test/muted", func(s *models.PushSubscription) {
		s.Preferences.V.MutedProviders = []int64{121}
	})
	subscription(t, client, "https://push.test/asleep", func(s *models.PushSubscription) {
		s.Preferences.V.Quiet = models.Quiet{Enabled: true, Start: "22:00", End: "07:00"}
	})

	client.Attempt(liftoff(121)).AssertSucceeded()

	push.AssertSentCount(1)
	push.AssertSent(func(req *httpclienttest.Request) bool { return req.URL == "https://push.test/wants" })
}

func TestAPushWithoutAKindIgnoresPreferences(t *testing.T) {
	client, push := pushClient(t)
	subscription(t, client, "https://push.test/no-liftoff", func(s *models.PushSubscription) {
		s.Preferences.V = models.Preferences{MutedProviders: []int64{121}, Quiet: models.Quiet{Enabled: true, Start: "00:00", End: "23:59"}}
	})

	client.Command("push:test").AssertSuccessful()

	push.AssertSentCount(1)
}

func TestAPushForOneSubscriptionSkipsTheOthers(t *testing.T) {
	client, push := pushClient(t)
	subscription(t, client, "https://push.test/a")
	target := subscription(t, client, "https://push.test/b")

	job := liftoff(121)
	job.SubscriptionID = &target.ID
	client.Attempt(job).AssertSucceeded()

	push.AssertSentCount(1)
	push.AssertSent(func(req *httpclienttest.Request) bool { return req.URL == "https://push.test/b" })
}

func TestQuietHoursWrapMidnightInTheSubscribersTimezone(t *testing.T) {
	client := tests.New(t)
	sub := subscription(t, client, "https://push.test/a", func(s *models.PushSubscription) {
		s.Timezone = "America/New_York"
		s.Preferences.V.Quiet = models.Quiet{Enabled: true, Start: "22:00", End: "07:00"}
	})

	cases := map[time.Time]bool{
		time.Date(2026, 12, 2, 3, 30, 0, 0, time.UTC):  true,  // 22:30 in New York
		time.Date(2026, 12, 2, 11, 0, 0, 0, time.UTC):  true,  // 06:00
		time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC):  false, // 07:00
		time.Date(2026, 12, 2, 23, 30, 0, 0, time.UTC): false, // 18:30
	}
	for at, want := range cases {
		client.TravelTo(at)
		quiet, err := sub.IsQuietNow(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if quiet != want {
			t.Errorf("IsQuietNow at %v = %v, want %v", at, quiet, want)
		}
	}

	sub.Preferences.V.Quiet = models.Quiet{Enabled: true, Start: "09:00", End: "17:00"}
	client.TravelTo(time.Date(2026, 12, 2, 15, 0, 0, 0, time.UTC))
	if quiet, _ := sub.IsQuietNow(client.Context()); !quiet {
		t.Error("10:00 in New York should be inside 09:00 to 17:00")
	}
}

func TestWantsChecksTheKindAndMutedProviders(t *testing.T) {
	sub := models.PushSubscription{}
	sub.Preferences.V = defaultPreferences()
	sub.Preferences.V.Docking = false
	sub.Preferences.V.MutedProviders = []int64{141}
	spacex, blueOrigin := int64(121), int64(141)

	cases := []struct {
		kind     string
		provider *int64
		want     bool
	}{
		{"liftoff", &spacex, true},
		{"liftoff", &blueOrigin, false},
		{"docking", nil, false},
		{"reminder", &spacex, true},
		{"schedule", nil, true},
		{"unknown", nil, false},
	}
	for _, c := range cases {
		if got := sub.Wants(c.kind, c.provider); got != c.want {
			t.Errorf("Wants(%s, %v) = %v, want %v", c.kind, c.provider, got, c.want)
		}
	}

	sub.Preferences.V.Reminder = 0
	if sub.Wants("reminder", &spacex) {
		t.Error("a reminder of 0 minutes should turn reminders off")
	}
}
