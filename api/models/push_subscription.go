package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// PushSubscription is one browser's web push subscription and what it wants to hear about.
type PushSubscription struct {
	ID              int64                `json:"id"`
	Endpoint        string               `json:"endpoint"`
	PublicKey       string               `json:"public_key"`
	AuthToken       string               `json:"auth_token"`
	ContentEncoding string               `json:"content_encoding"`
	Preferences     db.JSON[Preferences] `json:"preferences" db:",default"`
	Timezone        string               `json:"timezone"`
	CreatedAt       *time.Time           `json:"created_at"`
	UpdatedAt       *time.Time           `json:"updated_at"`
}

type Preferences struct {
	Reminder       int     `json:"reminder"`
	Liftoff        bool    `json:"liftoff"`
	Result         bool    `json:"result"`
	Schedule       bool    `json:"schedule"`
	Docking        bool    `json:"docking"`
	MutedProviders []int64 `json:"muted_providers"`
	Quiet          Quiet   `json:"quiet"`
}

type Quiet struct {
	Enabled bool   `json:"enabled"`
	Start   string `json:"start"`
	End     string `json:"end"`
}

func (s PushSubscription) Wants(kind string, providerID *int64) bool {
	p := s.Preferences.V

	enabled := false
	switch kind {
	case "reminder":
		enabled = p.Reminder > 0
	case "liftoff":
		enabled = p.Liftoff
	case "result":
		enabled = p.Result
	case "schedule":
		enabled = p.Schedule
	case "docking":
		enabled = p.Docking
	}

	return enabled && (providerID == nil || !slices.Contains(p.MutedProviders, *providerID))
}

// IsQuietNow handles quiet hours that wrap midnight, e.g. 22:00 to 07:00.
func (s PushSubscription) IsQuietNow(ctx context.Context) (bool, error) {
	quiet := s.Preferences.V.Quiet
	if !quiet.Enabled {
		return false, nil
	}

	location, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return false, err
	}
	now := date.Now(ctx).In(location).Format("15:04")

	if quiet.Start < quiet.End {
		return now >= quiet.Start && now < quiet.End, nil
	}

	return now >= quiet.Start || now < quiet.End, nil
}
