package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/tests"
)

func newSubscriptionBody() map[string]any {
	return map[string]any{
		"endpoint":         "https://web.push.apple.com/abc",
		"keys":             map[string]any{"p256dh": "public-key", "auth": "auth-token"},
		"content_encoding": "aes128gcm",
		"timezone":         "America/New_York",
	}
}

func preferencesBody(change ...func(map[string]any)) map[string]any {
	preferences := map[string]any{
		"reminder":        60,
		"liftoff":         false,
		"result":          true,
		"schedule":        true,
		"docking":         false,
		"muted_providers": []any{141},
		"quiet":           map[string]any{"enabled": true, "start": "23:00", "end": "06:30"},
	}
	for _, c := range change {
		c(preferences)
	}

	return map[string]any{"endpoint": "https://web.push.apple.com/abc", "timezone": "Europe/London", "preferences": preferences}
}

func TestThePushKeyIsTheVAPIDPublicKey(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).VAPIDPublicKey = "BPublicKey"

	client.GetJSON("/api/push/key").AssertOK().AssertExactJSON(map[string]any{"public_key": "BPublicKey"})
}

func TestSubscribingStoresTheSubscriptionAndAnswersWithDefaultPreferences(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/push/subscriptions", newSubscriptionBody()).
		AssertOK().
		AssertExactJSON(map[string]any{"preferences": map[string]any{
			"reminder":        0,
			"liftoff":         true,
			"result":          true,
			"schedule":        true,
			"docking":         true,
			"muted_providers": []any{},
			"quiet":           map[string]any{"enabled": false, "start": "22:00", "end": "07:00"},
		}})

	client.AssertDatabaseHas("push_subscriptions", db.Values{
		"endpoint":         "https://web.push.apple.com/abc",
		"public_key":       "public-key",
		"auth_token":       "auth-token",
		"content_encoding": "aes128gcm",
		"timezone":         "America/New_York",
	})
}

func TestSubscribingAgainUpdatesTheKeysAndKeepsThePreferences(t *testing.T) {
	client := tests.New(t)
	client.PostJSON("/api/push/subscriptions", newSubscriptionBody()).AssertOK()
	client.PatchJSON("/api/push/subscriptions", preferencesBody()).AssertOK()

	body := newSubscriptionBody()
	body["keys"] = map[string]any{"p256dh": "new-public-key", "auth": "new-auth-token"}
	client.PostJSON("/api/push/subscriptions", body).
		AssertOK().
		AssertJSONPath("preferences.reminder", 60)

	client.AssertDatabaseCount("push_subscriptions", 1)
	client.AssertDatabaseHas("push_subscriptions", db.Values{"public_key": "new-public-key", "auth_token": "new-auth-token"})
}

func TestSubscribingRejectsBadInput(t *testing.T) {
	client := tests.New(t)

	body := newSubscriptionBody()
	body["endpoint"] = "http://push.example.com/abc"
	body["content_encoding"] = "brotli"
	body["timezone"] = "Mars/Olympus_Mons"
	body["keys"] = map[string]any{"p256dh": ""}

	client.PostJSON("/api/push/subscriptions", body).
		AssertUnprocessable().
		AssertInvalid("endpoint", "content_encoding", "timezone", "keys.p256dh", "keys.auth")

	client.AssertDatabaseEmpty("push_subscriptions")
}

func TestUpdatingPreferencesSavesThemAndTheTimezone(t *testing.T) {
	client := tests.New(t)
	client.PostJSON("/api/push/subscriptions", newSubscriptionBody()).AssertOK()

	client.PatchJSON("/api/push/subscriptions", preferencesBody()).
		AssertOK().
		AssertExactJSON(map[string]any{"preferences": map[string]any{
			"reminder":        60,
			"liftoff":         false,
			"result":          true,
			"schedule":        true,
			"docking":         false,
			"muted_providers": []any{141},
			"quiet":           map[string]any{"enabled": true, "start": "23:00", "end": "06:30"},
		}})

	stored, err := model.Query[models.PushSubscription]().WhereEq("endpoint", "https://web.push.apple.com/abc").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Timezone != "Europe/London" || stored.Preferences.V.Reminder != 60 || stored.Preferences.V.MutedProviders[0] != 141 {
		t.Errorf("stored %+v", stored)
	}
}

func TestUpdatingPreferencesRejectsBadValues(t *testing.T) {
	client := tests.New(t)
	client.PostJSON("/api/push/subscriptions", newSubscriptionBody()).AssertOK()

	client.PatchJSON("/api/push/subscriptions", preferencesBody(func(p map[string]any) {
		p["reminder"] = 15
		p["quiet"] = map[string]any{"enabled": true, "start": "25:00", "end": "25:00"}
		delete(p, "muted_providers")
	})).
		AssertUnprocessable().
		AssertInvalid("preferences.reminder", "preferences.muted_providers", "preferences.quiet.start", "preferences.quiet.end")

	client.PatchJSON("/api/push/subscriptions", preferencesBody(func(p map[string]any) {
		p["quiet"] = map[string]any{"enabled": true, "start": "22:00", "end": "22:00"}
	})).
		AssertUnprocessable().
		AssertInvalid("preferences.quiet.end").
		AssertValid("preferences.quiet.start")
}

func TestUpdatingAnUnknownSubscriptionIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.PatchJSON("/api/push/subscriptions", preferencesBody()).AssertNotFound()
}

func TestUnsubscribingDeletesTheSubscription(t *testing.T) {
	client := tests.New(t)
	client.PostJSON("/api/push/subscriptions", newSubscriptionBody()).AssertOK()

	client.DeleteJSON("/api/push/subscriptions", map[string]any{"endpoint": "https://web.push.apple.com/abc"}).AssertNoContent()

	client.AssertDatabaseEmpty("push_subscriptions")
}
