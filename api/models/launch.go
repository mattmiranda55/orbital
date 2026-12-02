package models

import (
	"time"

	"go.laravel.com/db"

	"app/ll2"
)

const UpcomingLaunchesCacheKey = "api.launches.upcoming"

// CacheForever stands in for Laravel PHP's rememberForever; every cached value here is forgotten by the sync that changes it...
const CacheForever = 365 * 24 * time.Hour

type Launch struct {
	ID           string               `json:"id"`
	Net          time.Time            `json:"net"`
	LL2UpdatedAt time.Time            `json:"ll2_updated_at" db:"ll2_updated_at"`
	InSchedule   bool                 `json:"in_schedule"`
	Data         db.JSON[ll2.Launch]  `json:"data"`
	CreatedAt    *time.Time           `json:"created_at"`
	UpdatedAt    *time.Time           `json:"updated_at"`
}

type LaunchChange struct {
	ID        int64      `json:"id"`
	LaunchID  string     `json:"launch_id"`
	Field     string     `json:"field"`
	OldValue  *string    `json:"old_value"`
	NewValue  *string    `json:"new_value"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
