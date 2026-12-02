package jobs

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/ll2"
	"app/models"
	"app/services"
)

const iss = 4

type SyncStation struct{}

type station struct {
	ActiveExpeditions []struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Start any    `json:"start"`
	} `json:"active_expeditions"`
	OnboardCrew      any `json:"onboard_crew"`
	DockingLocations []struct {
		Name            string `json:"name"`
		CurrentlyDocked *struct {
			ID      int64  `json:"id"`
			Docking string `json:"docking"`
			Chaser  *struct {
				ID         int64 `json:"id"`
				Spacecraft struct {
					Name   string `json:"name"`
					Config struct {
						Name       string `json:"name"`
						HumanRated bool   `json:"human_rated"`
					} `json:"spacecraft_config"`
				} `json:"spacecraft"`
				Launch struct {
					Name string `json:"name"`
				} `json:"launch"`
			} `json:"flight_vehicle_chaser"`
		} `json:"currently_docked"`
	} `json:"docking_location"`
}

type crewMember struct {
	Astronaut struct {
		ID     int64  `json:"id"`
		Name   string `json:"name"`
		Agency struct {
			Abbrev any `json:"abbrev"`
		} `json:"agency"`
	} `json:"astronaut"`
	Role struct {
		Role any `json:"role"`
	} `json:"role"`
}

type CrewMember struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Role   any    `json:"role"`
	Agency any    `json:"agency"`
}

type Docked struct {
	Port    string       `json:"port"`
	Vehicle string       `json:"vehicle"`
	Family  string       `json:"family"`
	Flight  string       `json:"flight"`
	Docked  string       `json:"docked"`
	Crew    []CrewMember `json:"crew"`
}

type StationSnapshot struct {
	Expedition  Expedition   `json:"expedition"`
	OnboardCrew any          `json:"onboard_crew"`
	Docked      []Docked     `json:"docked"`
	OtherCrew   []CrewMember `json:"other_crew"`
}

type Expedition struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Start any    `json:"start"`
}

func (SyncStation) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{time.Minute, 5 * time.Minute},
		Timeout: 5 * time.Minute,
	}
}

func (SyncStation) Middleware() []queue.Middleware {
	return []queue.Middleware{WithoutOverlapping("sync-station", 5*time.Minute)}
}

func (SyncStation) Handle(ctx context.Context) error {
	station, err := getLL2[station](ctx, fmt.Sprintf("space_stations/%d/", iss))
	if err != nil {
		return err
	}
	if len(station.ActiveExpeditions) == 0 {
		return errors.New("LL2 lists no active expedition on the ISS")
	}
	expedition := station.ActiveExpeditions[0]

	// expedition and flight crews only change with a new expedition or a new vehicle, so each id costs one request ever
	expeditionCrew, err := cache.Remember(ctx, fmt.Sprintf("ll2.expedition.%d.crew", expedition.ID), models.CacheForever, func(ctx context.Context) ([]CrewMember, error) {
		found, err := getLL2[struct {
			Crew []crewMember `json:"crew"`
		}](ctx, fmt.Sprintf("expeditions/%d/", expedition.ID))

		return crew(found.Crew), err
	})
	if err != nil {
		return err
	}
	onBoard := make([]int64, len(expeditionCrew))
	for i, member := range expeditionCrew {
		onBoard[i] = member.ID
	}

	docked := []Docked{}
	var arrived []int64
	for _, port := range station.DockingLocations {
		event := port.CurrentlyDocked
		if event == nil {
			continue
		}
		// payload and station chasers have a different shape; fail rather than guess at it
		if event.Chaser == nil {
			return fmt.Errorf("unsupported docked vehicle at %s (docking event %d)", port.Name, event.ID)
		}
		flight := event.Chaser

		flightCrew := []CrewMember{}
		if flight.Spacecraft.Config.HumanRated {
			flightCrew, err = cache.Remember(ctx, fmt.Sprintf("ll2.flight.%d.crew", flight.ID), models.CacheForever, func(ctx context.Context) ([]CrewMember, error) {
				found, err := getLL2[struct {
					LaunchCrew []crewMember `json:"launch_crew"`
				}](ctx, fmt.Sprintf("spacecraft_flights/%d/", flight.ID))

				return crew(found.LaunchCrew), err
			})
			if err != nil {
				return err
			}
		}

		// launch crew who are still part of the current expedition
		stillAboard := []CrewMember{}
		for _, member := range flightCrew {
			if slices.Contains(onBoard, member.ID) {
				stillAboard = append(stillAboard, member)
				arrived = append(arrived, member.ID)
			}
		}

		docked = append(docked, Docked{
			Port:    port.Name,
			Vehicle: flight.Spacecraft.Name,
			Family:  family(flight.Spacecraft.Config.Name),
			Flight:  ll2.WithoutRocket(flight.Launch.Name),
			Docked:  event.Docking,
			Crew:    stillAboard,
		})
	}
	slices.SortStableFunc(docked, func(a, b Docked) int { return cmp.Compare(a.Docked, b.Docked) })

	// the first sync has nothing to compare against, so it announces nothing
	previous, err := model.Find[models.Snapshot](ctx, "station")
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return err
	default:
		var before StationSnapshot
		if err := json.Unmarshal(previous.Data.V, &before); err != nil {
			return err
		}
		if err := notifyDockings(ctx, before.Docked, docked); err != nil {
			return err
		}
	}

	otherCrew := []CrewMember{}
	for _, member := range expeditionCrew {
		if !slices.Contains(arrived, member.ID) {
			otherCrew = append(otherCrew, member)
		}
	}

	return models.PutSnapshot(ctx, "station", StationSnapshot{
		Expedition:  Expedition{ID: expedition.ID, Name: expedition.Name, Start: expedition.Start},
		OnboardCrew: station.OnboardCrew,
		Docked:      docked,
		OtherCrew:   otherCrew,
	})
}

// notifyDockings sees a vehicle moving ports as one departure and one arrival.
func notifyDockings(ctx context.Context, before, after []Docked) error {
	key := func(d Docked) string { return d.Port + "|" + d.Vehicle }
	keys := func(list []Docked) []string {
		out := make([]string, len(list))
		for i, d := range list {
			out[i] = key(d)
		}

		return out
	}
	beforeKeys, afterKeys := keys(before), keys(after)
	docking := "docking"

	for _, d := range after {
		if slices.Contains(beforeKeys, key(d)) {
			continue
		}
		_, err := queue.Dispatch(ctx, SendPush{
			Kind:  &docking,
			Key:   "docked:" + key(d) + "|" + d.Docked,
			Title: d.Vehicle + " docked",
			Body:  d.Flight + " is at " + d.Port + ".",
			URL:   "/station",
			Tag:   "port-" + d.Port,
		})
		if err != nil {
			return err
		}
	}

	for _, d := range before {
		if slices.Contains(afterKeys, key(d)) {
			continue
		}
		_, err := queue.Dispatch(ctx, SendPush{
			Kind:  &docking,
			Key:   "undocked:" + key(d) + "|" + d.Docked,
			Title: d.Vehicle + " undocked",
			Body:  "Left " + d.Port + ".",
			URL:   "/station",
			Tag:   "port-" + d.Port,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func crew(members []crewMember) []CrewMember {
	out := make([]CrewMember, len(members))
	for i, member := range members {
		out[i] = CrewMember{
			ID:     member.Astronaut.ID,
			Name:   member.Astronaut.Name,
			Role:   member.Role.Role,
			Agency: member.Astronaut.Agency.Abbrev,
		}
	}

	return out
}

func family(configuration string) string {
	for _, name := range []string{"Dragon", "Soyuz", "Progress", "Cygnus"} {
		if strings.Contains(configuration, name) {
			return strings.ToLower(name)
		}
	}

	return "other"
}

func getLL2[T any](ctx context.Context, path string) (T, error) {
	return httpclient.AcceptJSON().Timeout(90*time.Second).EnsureSuccessful().GetJSON[T](ctx, services.From(ctx).LL2BaseURL+"/"+path)
}
