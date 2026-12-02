package feature_test

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/ll2"
	"app/models"
	"app/services"
)

var statusNames = map[int][2]string{
	1: {"Go for Launch", "Go"},
	2: {"To Be Determined", "TBD"},
	3: {"Launch Successful", "Success"},
	4: {"Launch Failure", "Failure"},
	6: {"Launch in Flight", "In Flight"},
	7: {"Launch was a Partial Failure", "Partial Failure"},
	8: {"To Be Confirmed", "TBC"},
	9: {"Payload Deployed", "Payload Deployed"},
}

// detailedLaunch is an LL2 mode=detailed launch with only the fields the app reads.
func detailedLaunch(id string, status int, net time.Time, updated time.Time, change ...func(map[string]any)) map[string]any {
	name := statusNames[status]
	launch := map[string]any{
		"id":            id,
		"name":          "Falcon 9 Block 5 | Starlink " + id,
		"response_mode": "detailed",
		"launch_service_provider": map[string]any{
			"id":          121,
			"name":        "SpaceX",
			"abbrev":      "SpX",
			"social_logo": map[string]any{"image_url": "https://img.test/spacex.png"},
		},
		"rocket": map[string]any{
			"configuration": map[string]any{
				"full_name":           "Falcon 9 Block 5",
				"description":         "Two-stage rocket",
				"length":              70,
				"successful_launches": 400,
			},
			"launcher_stage": []any{},
		},
		"status":        map[string]any{"id": status, "name": name[0], "abbrev": name[1]},
		"net":           net.UTC().Format(time.RFC3339),
		"net_precision": map[string]any{"name": "Minute"},
		"window_start":  net.UTC().Format(time.RFC3339),
		"window_end":    net.UTC().Add(time.Hour).Format(time.RFC3339),
		"image":         map[string]any{"thumbnail_url": "https://img.test/launch.jpg"},
		"pad": map[string]any{
			"name":      "SLC-40",
			"location":  map[string]any{"name": "Cape Canaveral SFS, FL, USA", "timezone_name": "America/New_York"},
			"latitude":  28.56,
			"longitude": -80.57,
			"map_url":   "https://maps.test/slc-40",
		},
		"mission":                          map[string]any{"type": "Communications", "orbit": map[string]any{"name": "Low Earth Orbit", "abbrev": "LEO"}, "description": "Starlink satellites"},
		"probability":                      90,
		"weather_concerns":                 nil,
		"webcast_live":                     false,
		"vid_urls":                         nil,
		"info_urls":                        []any{},
		"timeline":                         nil,
		"updates":                          []any{},
		"agency_launch_attempt_count_year": 120,
		"pad_launch_attempt_count":         300,
		"pad_turnaround":                   "P2DT6H",
		"flightclub_url":                   nil,
		"last_updated":                     updated.UTC().Format(time.RFC3339),
	}
	for _, c := range change {
		c(launch)
	}

	return launch
}

func page(next any, results ...map[string]any) map[string]any {
	return map[string]any{"next": next, "results": results}
}

type storedData = ll2.Launch

// storedLaunch is a launches row as a sync would have written it.
func storedLaunch(t *testing.T, client *laraveltest.Client, id, abbrev string, net time.Time, inSchedule bool, change ...func(*ll2.Launch)) models.Launch {
	t.Helper()

	precision := "Minute"
	data := ll2.Launch{
		ID:           id,
		Name:         "Starlink " + id,
		Provider:     ll2.Provider{ID: 121, Name: "SpaceX"},
		Rocket:       "Falcon 9 Block 5",
		Status:       ll2.Status{Key: "go", Name: abbrev, Abbrev: abbrev},
		Net:          net.UTC().Format(time.RFC3339),
		NetPrecision: &precision,
		VidURLs:      []ll2.Video{},
		InfoURLs:     []ll2.Link{},
		Timeline:     []ll2.Step{},
		Updates:      []ll2.Update{},
		LastUpdated:  net.UTC().Format(time.RFC3339),
	}
	for _, c := range change {
		c(&data)
	}

	launch := models.Launch{
		ID:           id,
		Net:          net.UTC(),
		LL2UpdatedAt: net.UTC(),
		InSchedule:   inSchedule,
		Data:         db.JSON[ll2.Launch]{V: data},
	}
	if err := model.Create(client.Context(), &launch); err != nil {
		t.Fatal(err)
	}

	return launch
}

func defaultPreferences() models.Preferences {
	return models.Preferences{
		Reminder:       30,
		Liftoff:        true,
		Result:         true,
		Schedule:       true,
		Docking:        true,
		MutedProviders: []int64{},
		Quiet:          models.Quiet{Enabled: false, Start: "22:00", End: "07:00"},
	}
}

// subscription stores a push subscription with real browser keys, so webpush-go can encrypt to it.
func subscription(t *testing.T, client *laraveltest.Client, endpoint string, change ...func(*models.PushSubscription)) models.PushSubscription {
	t.Helper()

	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	if _, err := rand.Read(auth); err != nil {
		t.Fatal(err)
	}

	sub := models.PushSubscription{
		Endpoint:        endpoint,
		PublicKey:       base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
		AuthToken:       base64.RawURLEncoding.EncodeToString(auth),
		ContentEncoding: "aes128gcm",
		Preferences:     db.JSON[models.Preferences]{V: defaultPreferences()},
		Timezone:        "UTC",
	}
	for _, c := range change {
		c(&sub)
	}
	if err := model.Create(client.Context(), &sub); err != nil {
		t.Fatal(err)
	}

	return sub
}

// useRealVAPIDKeys swaps the placeholder keys for a pair webpush-go can sign with.
func useRealVAPIDKeys(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	vapid := services.From(client.Context())
	vapid.VAPIDPrivateKey = private
	vapid.VAPIDPublicKey = public
}

func pngImage(t *testing.T, width, height int) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := range width {
		for y := range height {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 200, A: 255})
		}
	}

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}

	return out.Bytes()
}
