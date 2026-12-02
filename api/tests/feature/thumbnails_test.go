package feature_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/commands"
	"app/jobs"
	"app/ll2"
	"app/models"
	"app/tests"
	"app/thumbs"
)

func TestASignedThumbnailIsFetchedOnceAndServedAsWebP(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	images := httpclienttest.New(client).
		Respond("img.test/*", httpclienttest.Text(string(pngImage(t, 400, 200))).WithHeader("Content-Type", "image/png")).
		PreventStrayRequests()
	source := "https://img.test/spacex.png"
	link := thumbs.URL(client.Context(), &source, 96)

	client.Get(*link).
		AssertOK().
		AssertHeader("Content-Type", "image/webp").
		AssertHeader("Cache-Control", "public, max-age=31536000, immutable")
	client.Get(*link).AssertOK()

	images.AssertSentCount(1)
	stored, err := storage.Exists(client.Context(), thumbs.Path(source, 96))
	if err != nil || !stored {
		t.Fatalf("the thumbnail was not stored at %s: %v", thumbs.Path(source, 96), err)
	}
}

func TestThumbnailsRefuseUnsignedOrTamperedLinks(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	images := httpclienttest.New(client)
	source := "https://img.test/spacex.png"
	link := *thumbs.URL(client.Context(), &source, 96)

	client.Get("/api/thumb?u=https%3A%2F%2Fimg.test%2Fspacex.png&w=96").AssertForbidden()
	client.Get(strings.Replace(link, "w=96", "w=2000", 1)).AssertForbidden()
	client.Get(strings.Replace(link, "spacex", "evil", 1)).AssertForbidden()

	images.AssertNothingSent()
}

func TestResigningSwapsPHPSignedLinksInLaunchesAndNews(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	httpclienttest.New(client).Respond("img.test/*", httpclienttest.Text(string(pngImage(t, 200, 200))))
	phpLogo := "/api/thumb?u=https%3A%2F%2Fimg.test%2Fspacex.png&w=96&signature=0123abcd"
	phpImage := "/api/thumb?u=https%3A%2F%2Fimg.test%2Fnews.jpg&w=800&signature=4567ef01"

	storedLaunch(t, client, "past", "Success", time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), false, func(l *ll2.Launch) {
		l.Provider.Logo = &phpLogo
	})
	if err := models.PutSnapshot(client.Context(), "news", []jobs.NewsArticle{{Title: "Starship", Image: &phpImage, Thumb: nil, Launches: []string{}}}); err != nil {
		t.Fatal(err)
	}

	client.Get(phpLogo).AssertForbidden()

	client.Command("thumbs:resign").
		AssertSuccessful().
		AssertErrorOutputContains("Re-signed 1 launches").
		AssertErrorOutputContains("Re-signed 1 news articles")

	launch, err := model.Find[models.Launch](client.Context(), "past")
	if err != nil {
		t.Fatal(err)
	}
	client.Get(*launch.Data.V.Provider.Logo).AssertOK()

	news, err := model.Find[models.Snapshot](client.Context(), "news")
	if err != nil {
		t.Fatal(err)
	}
	var articles []jobs.NewsArticle
	if err := json.Unmarshal(news.Data.V, &articles); err != nil {
		t.Fatal(err)
	}
	if articles[0].Thumb != nil {
		t.Errorf("a missing thumb became %q", *articles[0].Thumb)
	}
	client.Get(*articles[0].Image).AssertOK()
}

func TestPruningPushDeliveriesKeepsTheLastSixtyDays(t *testing.T) {
	client := tests.New(t)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	sub := subscription(t, client, "https://push.test/a")

	err := db.Table("push_deliveries").Insert(client.Context(),
		db.Values{"push_subscription_id": sub.ID, "key": "old", "created_at": now.AddDate(0, 0, -61)},
		db.Values{"push_subscription_id": sub.ID, "key": "recent", "created_at": now.AddDate(0, 0, -59)},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := commands.PrunePushDeliveries(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("push_deliveries", db.Values{"key": "old"})
	client.AssertDatabaseHas("push_deliveries", db.Values{"key": "recent"})
}
