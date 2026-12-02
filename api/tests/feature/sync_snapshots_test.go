package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/tests"
)

func astronaut(id int, name, role, agency string) map[string]any {
	return map[string]any{
		"astronaut": map[string]any{"id": id, "name": name, "agency": map[string]any{"abbrev": agency}},
		"role":      map[string]any{"role": role},
	}
}

// docked is `any` so a bare nil encodes as null; JSON v2 encodes a nil map as {}.
func port(name string, docked any) map[string]any {
	return map[string]any{"name": name, "currently_docked": docked}
}

func dragon(eventID, flightID int, docking string) map[string]any {
	return map[string]any{
		"id":      eventID,
		"docking": docking,
		"flight_vehicle_chaser": map[string]any{
			"id": flightID,
			"spacecraft": map[string]any{
				"name":              "Crew Dragon Endurance",
				"spacecraft_config": map[string]any{"name": "Crew Dragon", "human_rated": true},
			},
			"launch": map[string]any{"name": "Falcon 9 Block 5 | Crew-12"},
		},
	}
}

func progress(eventID, flightID int, docking string) map[string]any {
	return map[string]any{
		"id":      eventID,
		"docking": docking,
		"flight_vehicle_chaser": map[string]any{
			"id": flightID,
			"spacecraft": map[string]any{
				"name":              "Progress MS-33",
				"spacecraft_config": map[string]any{"name": "Progress MS", "human_rated": false},
			},
			"launch": map[string]any{"name": "Soyuz 2.1a | Progress MS-33"},
		},
	}
}

func issWith(ports ...map[string]any) map[string]any {
	return map[string]any{
		"active_expeditions": []any{map[string]any{"id": 90, "name": "Expedition 74", "start": "2026-10-01T00:00:00Z"}},
		"onboard_crew":       7,
		"docking_location":   ports,
	}
}

func TestTheStationSyncAnnouncesArrivalsAndDeparturesAfterTheFirstRun(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client, queuetest.Only(jobs.SendPush{}))
	ll2 := httpclienttest.New(client).
		Respond("ll2.test/2.3.0/space_stations/4/", httpclienttest.NewSequence(
			httpclienttest.JSON(issWith(
				port("Harmony Forward", dragon(1, 500, "2026-11-01T10:00:00Z")),
				port("Zvezda Aft", progress(2, 501, "2026-10-20T10:00:00Z")),
				port("Poisk Zenith", nil),
			)),
			httpclienttest.JSON(issWith(
				port("Harmony Forward", dragon(1, 500, "2026-11-01T10:00:00Z")),
				port("Poisk Zenith", progress(3, 502, "2026-12-01T10:00:00Z")),
			)),
		)).
		Respond("ll2.test/2.3.0/expeditions/90/", httpclienttest.JSON(map[string]any{"crew": []any{
			astronaut(1, "Jessica Meir", "Commander", "NASA"),
			astronaut(2, "Oleg Kononenko", "Flight Engineer", "RFSA"),
		}})).
		Respond("ll2.test/2.3.0/spacecraft_flights/500/", httpclienttest.JSON(map[string]any{"launch_crew": []any{
			astronaut(1, "Jessica Meir", "Commander", "NASA"),
			astronaut(3, "Already Home", "Pilot", "ESA"),
		}})).
		PreventStrayRequests()

	client.Attempt(jobs.SyncStation{}).AssertSucceeded()

	queued.AssertNothingPushed()
	client.GetJSON("/api/station").AssertOK().AssertExactJSON(map[string]any{
		"expedition":   map[string]any{"id": 90, "name": "Expedition 74", "start": "2026-10-01T00:00:00Z"},
		"onboard_crew": 7,
		"docked": []any{
			map[string]any{"port": "Zvezda Aft", "vehicle": "Progress MS-33", "family": "progress", "flight": "Progress MS-33", "docked": "2026-10-20T10:00:00Z", "crew": []any{}},
			map[string]any{"port": "Harmony Forward", "vehicle": "Crew Dragon Endurance", "family": "dragon", "flight": "Crew-12", "docked": "2026-11-01T10:00:00Z", "crew": []any{
				map[string]any{"id": 1, "name": "Jessica Meir", "role": "Commander", "agency": "NASA"},
			}},
		},
		"other_crew": []any{
			map[string]any{"id": 2, "name": "Oleg Kononenko", "role": "Flight Engineer", "agency": "RFSA"},
		},
	})

	client.Attempt(jobs.SyncStation{}).AssertSucceeded()

	queued.AssertPushedTimes[jobs.SendPush](2)
	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool {
		p := job.Job
		return *p.Kind == "docking" && p.Key == "docked:Poisk Zenith|Progress MS-33|2026-12-01T10:00:00Z" &&
			p.Title == "Progress MS-33 docked" && p.Body == "Progress MS-33 is at Poisk Zenith." && p.Tag == "port-Poisk Zenith" && p.URL == "/station"
	})
	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool {
		p := job.Job
		return p.Key == "undocked:Zvezda Aft|Progress MS-33|2026-10-20T10:00:00Z" && p.Title == "Progress MS-33 undocked" && p.Body == "Left Zvezda Aft."
	})
	// crews are fetched once per expedition and flight, however many syncs run
	ll2.AssertSentCount(4)
}

func TestAnUnsupportedDockedVehicleFailsTheStationSync(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond("ll2.test/2.3.0/space_stations/4/", httpclienttest.JSON(issWith(
			port("Unity Nadir", map[string]any{"id": 9, "docking": "2026-11-01T10:00:00Z", "flight_vehicle_chaser": nil}),
		))).
		Respond("ll2.test/2.3.0/expeditions/90/", httpclienttest.JSON(map[string]any{"crew": []any{}}))

	client.Attempt(jobs.SyncStation{}).AssertFailed()

	client.AssertDatabaseEmpty("snapshots")
}

func TestTheNewsSyncKeepsTheArticleFieldsAndSignsThumbnails(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	httpclienttest.New(client).
		Respond("snapi.test/v4/articles/?limit=50", httpclienttest.JSON(map[string]any{"results": []any{
			map[string]any{
				"id": 101, "title": "Starship flies", "url": "https://news.test/starship", "news_site": "SpaceNews",
				"summary": "It flew.", "published_at": "2026-12-01T09:00:00Z", "featured": true, "authors": []any{"Someone"},
				"image_url": "https://img.test/starship.jpg",
				"launches":  []any{map[string]any{"launch_id": "abc", "provider": "Launch Library 2"}},
			},
			map[string]any{
				"id": 102, "title": "No picture", "url": "https://news.test/none", "news_site": "NASA",
				"summary": "", "published_at": "2026-12-01T08:00:00Z", "featured": false,
				"image_url": nil, "launches": []any{},
			},
		}})).
		Respond("img.test/*", httpclienttest.Text(string(pngImage(t, 1200, 600)))).
		PreventStrayRequests()

	client.Attempt(jobs.SyncNews{}).AssertSucceeded()

	res := client.GetJSON("/api/news").
		AssertOK().
		AssertJSON([]any{
			map[string]any{"id": 101, "title": "Starship flies", "news_site": "SpaceNews", "featured": true, "launches": []any{"abc"}},
			map[string]any{"id": 102, "image": nil, "thumb": nil, "launches": []any{}},
		}).
		AssertJSONMissingPath("0.authors").
		AssertJSONPathWhere("0.image", func(link string) bool { return strings.Contains(link, "w=800") }).
		AssertJSONPathWhere("0.thumb", func(link string) bool { return strings.Contains(link, "w=160") })

	articles := res.JSON[[]jobs.NewsArticle]()
	client.Get(*articles[0].Thumb).AssertOK().AssertHeader("Content-Type", "image/webp")
}

func TestTheTleSyncKeepsOnlyTheElementsTheAppReads(t *testing.T) {
	client := tests.New(t)
	celestrak := httpclienttest.New(client).
		Respond("celestrak.test/*", httpclienttest.JSON([]any{map[string]any{
			"OBJECT_NAME": "ISS (ZARYA)", "OBJECT_ID": "1998-067A", "EPOCH": "2026-12-01T10:00:00", "MEAN_MOTION": 15.5,
			"ECCENTRICITY": 0.0004, "INCLINATION": 51.64, "RA_OF_ASC_NODE": 10.0, "ARG_OF_PERICENTER": 20.0, "MEAN_ANOMALY": 30.0,
			"NORAD_CAT_ID": 25544, "ELEMENT_SET_NO": 999, "REV_AT_EPOCH": 50000, "BSTAR": 0.0002, "MEAN_MOTION_DOT": 0.0001,
			"MEAN_MOTION_DDOT": 0, "CLASSIFICATION_TYPE": "U", "EPHEMERIS_TYPE": 0,
		}})).
		PreventStrayRequests()

	client.Attempt(jobs.SyncTle{}).AssertSucceeded()

	celestrak.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "CATNR=25544") && strings.Contains(req.URL, "FORMAT=json")
	})
	client.GetJSON("/api/tle").
		AssertOK().
		AssertJSONCount("", 15).
		AssertJSONPath("NORAD_CAT_ID", 25544).
		AssertJSONMissingPath("CLASSIFICATION_TYPE")
}
