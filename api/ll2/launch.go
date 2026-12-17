package ll2

import (
	"context"
	"time"

	"go.laravel.com/date"
)

// Launch is the trimmed launch the app stores in launches.data and serves; `any` fields pass LL2's values through unchanged.
type Launch struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	Provider       Provider      `json:"provider"`
	Rocket         string        `json:"rocket"`
	Status         Status        `json:"status"`
	Net            string        `json:"net"`
	NetPrecision   *string       `json:"net_precision"`
	WindowStart    *string       `json:"window_start"`
	WindowEnd      *string       `json:"window_end"`
	Image          *string       `json:"image"`
	Pad            Pad           `json:"pad"`
	Mission        *Mission      `json:"mission"`
	Configuration  Configuration `json:"configuration"`
	Booster        *Booster      `json:"booster"`
	Probability    any           `json:"probability"`
	WeatherConcern any           `json:"weather_concerns"`
	WebcastLive    any           `json:"webcast_live"`
	VidURLs        []Video       `json:"vid_urls"`
	InfoURLs       []Link        `json:"info_urls"`
	Timeline       []Step        `json:"timeline"`
	Updates        []Update      `json:"updates"`
	Stats          Stats         `json:"stats"`
	FlightclubURL  any           `json:"flightclub_url"`
	LastUpdated    string        `json:"last_updated"`
}

type Provider struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Abbrev any     `json:"abbrev"`
	Logo   *string `json:"logo"`
}

type Status struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Abbrev string `json:"abbrev"`
}

type Pad struct {
	Name     any `json:"name"`
	Location any `json:"location"`
	TZ       any `json:"tz"`
	Lat      any `json:"lat"`
	Lon      any `json:"lon"`
	MapURL   any `json:"map_url"`
}

type Mission struct {
	Type        any    `json:"type"`
	Orbit       *Orbit `json:"orbit"`
	Description any    `json:"description"`
}

type Orbit struct {
	Name   any `json:"name"`
	Abbrev any `json:"abbrev"`
}

type Configuration struct {
	FullName           any `json:"full_name"`
	Description        any `json:"description"`
	Length             any `json:"length"`
	Diameter           any `json:"diameter"`
	LeoCapacity        any `json:"leo_capacity"`
	GtoCapacity        any `json:"gto_capacity"`
	LaunchCost         any `json:"launch_cost"`
	SuccessfulLaunches any `json:"successful_launches"`
	FailedLaunches     any `json:"failed_launches"`
	SuccessfulLandings any `json:"successful_landings"`
	AttemptedLandings  any `json:"attempted_landings"`
}

type Booster struct {
	SerialNumber         any      `json:"serial_number"`
	LauncherFlightNumber any      `json:"launcher_flight_number"`
	Reused               any      `json:"reused"`
	TurnAroundTime       *string  `json:"turn_around_time"`
	PreviousFlight       *string  `json:"previous_flight"`
	Landing              *Landing `json:"landing"`
}

type Landing struct {
	Attempt           any `json:"attempt"`
	Location          any `json:"location"`
	Abbrev            any `json:"abbrev"`
	Type              any `json:"type"`
	DownrangeDistance any `json:"downrange_distance"`
	Description       any `json:"description"`
}

type Video struct {
	Title     any `json:"title"`
	Publisher any `json:"publisher"`
	Source    any `json:"source"`
	URL       any `json:"url"`
	StartTime any `json:"start_time"`
	Live      any `json:"live"`
}

type Link struct {
	Title  any `json:"title"`
	Source any `json:"source"`
	URL    any `json:"url"`
}

type Step struct {
	RelativeTime any      `json:"relative_time"`
	Type         StepType `json:"type"`
}

type StepType struct {
	Abbrev      any `json:"abbrev"`
	Description any `json:"description"`
}

type Update struct {
	Comment   any `json:"comment"`
	CreatedOn any `json:"created_on"`
	InfoURL   any `json:"info_url"`
}

type Stats struct {
	AgencyLaunchAttemptCountYear any     `json:"agency_launch_attempt_count_year"`
	PadLaunchAttemptCount        any     `json:"pad_launch_attempt_count"`
	PadTurnaround                *string `json:"pad_turnaround"`
}

// NetTime parses the NET; LL2 always sends it as RFC 3339.
func (l Launch) NetTime() (time.Time, error) {
	return time.Parse(time.RFC3339, l.Net)
}

// IsFinished counts a flight an hour past liftoff as done too, because LL2 can take hours to post a result.
func (l Launch) IsFinished(ctx context.Context) (bool, error) {
	switch l.Status.Abbrev {
	case "Success", "Failure", "Partial Failure", "Payload Deployed":
		return true, nil
	case "In Flight":
		net, err := l.NetTime()
		if err != nil {
			return false, err
		}

		return net.Add(time.Hour).Before(date.Now(ctx)), nil
	}

	return false, nil
}
