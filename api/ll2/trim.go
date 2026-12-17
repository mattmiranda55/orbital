package ll2

import (
	"context"
	"fmt"
	"strings"

	"app/humanize"
	"app/thumbs"
)

// Detailed is the slice of an LL2 mode=detailed launch that Trim reads.
type Detailed struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	ResponseMode string `json:"response_mode"`
	Provider     struct {
		ID         int64 `json:"id"`
		Name       string `json:"name"`
		Abbrev     any    `json:"abbrev"`
		SocialLogo *struct {
			ImageURL *string `json:"image_url"`
		} `json:"social_logo"`
	} `json:"launch_service_provider"`
	Rocket struct {
		Configuration struct {
			Configuration
			FullName string `json:"full_name"`
		} `json:"configuration"`
		LauncherStage []stage `json:"launcher_stage"`
	} `json:"rocket"`
	Status struct {
		ID     int    `json:"id"`
		Name   string `json:"name"`
		Abbrev string `json:"abbrev"`
	} `json:"status"`
	Net          string `json:"net"`
	NetPrecision *struct {
		Name *string `json:"name"`
	} `json:"net_precision"`
	WindowStart *string `json:"window_start"`
	WindowEnd   *string `json:"window_end"`
	Image       *struct {
		ThumbnailURL *string `json:"thumbnail_url"`
	} `json:"image"`
	Pad struct {
		Name     any `json:"name"`
		Location struct {
			Name         any `json:"name"`
			TimezoneName any `json:"timezone_name"`
		} `json:"location"`
		Latitude  any `json:"latitude"`
		Longitude any `json:"longitude"`
		MapURL    any `json:"map_url"`
	} `json:"pad"`
	Mission *struct {
		Type        any    `json:"type"`
		Orbit       *Orbit `json:"orbit"`
		Description any    `json:"description"`
	} `json:"mission"`
	Probability                  any      `json:"probability"`
	WeatherConcerns              any      `json:"weather_concerns"`
	WebcastLive                  any      `json:"webcast_live"`
	VidURLs                      []Video  `json:"vid_urls"`
	InfoURLs                     []Link   `json:"info_urls"`
	Timeline                     []Step   `json:"timeline"`
	Updates                      []Update `json:"updates"`
	AgencyLaunchAttemptCountYear any      `json:"agency_launch_attempt_count_year"`
	PadLaunchAttemptCount        any      `json:"pad_launch_attempt_count"`
	PadTurnaround                *string  `json:"pad_turnaround"`
	FlightclubURL                any      `json:"flightclub_url"`
	LastUpdated                  string   `json:"last_updated"`
}

type stage struct {
	Type     string `json:"type"`
	Launcher *struct {
		SerialNumber any `json:"serial_number"`
	} `json:"launcher"`
	LauncherFlightNumber any     `json:"launcher_flight_number"`
	Reused               any     `json:"reused"`
	TurnAroundTime       *string `json:"turn_around_time"`
	PreviousFlight       *struct {
		Name string `json:"name"`
	} `json:"previous_flight"`
	Landing *struct {
		Attempt         any `json:"attempt"`
		LandingLocation *struct {
			Name   any `json:"name"`
			Abbrev any `json:"abbrev"`
		} `json:"landing_location"`
		Type struct {
			Abbrev any `json:"abbrev"`
		} `json:"type"`
		DownrangeDistance any `json:"downrange_distance"`
		Description       any `json:"description"`
	} `json:"landing"`
}

func Trim(ctx context.Context, launch Detailed) (Launch, error) {
	status, err := statusOf(launch.Status.ID, launch.Status.Name, launch.Status.Abbrev)
	if err != nil {
		return Launch{}, err
	}

	// social_logo is the square avatar mark (SpaceX X, Blue Origin feather); the wide wordmark logo is unreadable at tile size...
	var logoSource *string
	if launch.Provider.SocialLogo != nil {
		logoSource = launch.Provider.SocialLogo.ImageURL
	}
	logo := thumbs.URL(ctx, logoSource, 96)

	booster, err := boosterOf(launch.Rocket.LauncherStage)
	if err != nil {
		return Launch{}, err
	}
	padTurnaround, err := humanized(launch.PadTurnaround)
	if err != nil {
		return Launch{}, err
	}

	trimmed := Launch{
		ID:   launch.ID,
		Name: WithoutRocket(launch.Name),
		Provider: Provider{
			ID:     launch.Provider.ID,
			Name:   launch.Provider.Name,
			Abbrev: launch.Provider.Abbrev,
			Logo:   logo,
		},
		Rocket:      launch.Rocket.Configuration.FullName,
		Status:      status,
		Net:         launch.Net,
		WindowStart: launch.WindowStart,
		WindowEnd:   launch.WindowEnd,
		Pad: Pad{
			Name:     launch.Pad.Name,
			Location: launch.Pad.Location.Name,
			TZ:       launch.Pad.Location.TimezoneName,
			Lat:      launch.Pad.Latitude,
			Lon:      launch.Pad.Longitude,
			MapURL:   launch.Pad.MapURL,
		},
		Configuration:  launch.Rocket.Configuration.Configuration,
		Booster:        booster,
		Probability:    launch.Probability,
		WeatherConcern: launch.WeatherConcerns,
		WebcastLive:    launch.WebcastLive,
		VidURLs:        orEmpty(launch.VidURLs),
		InfoURLs:       orEmpty(launch.InfoURLs),
		Timeline:       orEmpty(launch.Timeline),
		Updates:        orEmpty(launch.Updates),
		Stats: Stats{
			AgencyLaunchAttemptCountYear: launch.AgencyLaunchAttemptCountYear,
			PadLaunchAttemptCount:        launch.PadLaunchAttemptCount,
			PadTurnaround:                padTurnaround,
		},
		FlightclubURL: launch.FlightclubURL,
		LastUpdated:   launch.LastUpdated,
	}
	trimmed.Configuration.FullName = launch.Rocket.Configuration.FullName

	// null on far-future launches like Artemis VI; the app shows those month-only...
	if launch.NetPrecision != nil {
		trimmed.NetPrecision = launch.NetPrecision.Name
	}
	if launch.Image != nil {
		trimmed.Image = launch.Image.ThumbnailURL
	}
	if launch.Mission != nil {
		trimmed.Mission = &Mission{Type: launch.Mission.Type, Orbit: launch.Mission.Orbit, Description: launch.Mission.Description}
	}

	return trimmed, nil
}

// WithoutRocket turns "Falcon 9 Block 5 | Starlink Group 15-16" into "Starlink Group 15-16".
func WithoutRocket(name string) string {
	if _, after, found := strings.Cut(name, " | "); found {
		return after
	}

	return name
}

// statusOf maps LL2 status ids to the app's four status colours; an unknown id fails so new statuses get noticed.
func statusOf(id int, name, abbrev string) (Status, error) {
	var key string
	switch id {
	case 1, 3, 6, 9:
		key = "go"
	case 2:
		key = "tbd"
	case 8:
		key = "tbc"
	case 4, 5, 7:
		key = "hold"
	default:
		return Status{}, fmt.Errorf("ll2: unknown launch status %d (%s)", id, name)
	}

	return Status{Key: key, Name: name, Abbrev: abbrev}, nil
}

func boosterOf(stages []stage) (*Booster, error) {
	var core *stage
	for i := range stages {
		if stages[i].Type == "Core" {
			core = &stages[i]
			break
		}
	}
	if core == nil || core.Launcher == nil {
		return nil, nil
	}

	turnAround, err := humanized(core.TurnAroundTime)
	if err != nil {
		return nil, err
	}

	booster := &Booster{
		SerialNumber:         core.Launcher.SerialNumber,
		LauncherFlightNumber: core.LauncherFlightNumber,
		Reused:               core.Reused,
		TurnAroundTime:       turnAround,
	}
	if core.PreviousFlight != nil {
		previous := WithoutRocket(core.PreviousFlight.Name)
		booster.PreviousFlight = &previous
	}
	if landing := core.Landing; landing != nil && landing.LandingLocation != nil {
		booster.Landing = &Landing{
			Attempt:           landing.Attempt,
			Location:          landing.LandingLocation.Name,
			Abbrev:            landing.LandingLocation.Abbrev,
			Type:              landing.Type.Abbrev,
			DownrangeDistance: landing.DownrangeDistance,
			Description:       landing.Description,
		}
	}

	return booster, nil
}

func humanized(duration *string) (*string, error) {
	if duration == nil {
		return nil, nil
	}

	text, err := humanize.ISODuration(*duration)
	if err != nil {
		return nil, err
	}

	return &text, nil
}

func orEmpty[T any](items []T) []T {
	if items == nil {
		return []T{}
	}

	return items
}
