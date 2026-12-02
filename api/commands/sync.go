package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/queue"

	"app/jobs"
)

type SyncLaunches struct {
	full bool
}

func (*SyncLaunches) Name() string        { return "launches:sync" }
func (*SyncLaunches) Description() string { return "Pull upcoming launches from Launch Library 2" }

func (c *SyncLaunches) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.full, "full", false, "Fetch every page and drop launches that left the schedule")
}

func (c *SyncLaunches) Run(ctx context.Context, _ *console.Console) error {
	return queue.DispatchSync(ctx, jobs.SyncUpcomingLaunches{FullSweep: c.full})
}

type SyncStation struct{}

func (*SyncStation) Name() string        { return "station:sync" }
func (*SyncStation) Description() string { return "Pull ISS docked vehicles and crew from Launch Library 2" }

func (*SyncStation) Run(ctx context.Context, _ *console.Console) error {
	return queue.DispatchSync(ctx, jobs.SyncStation{})
}

type SyncNews struct{}

func (*SyncNews) Name() string        { return "news:sync" }
func (*SyncNews) Description() string { return "Pull the latest articles from the Spaceflight News API" }

func (*SyncNews) Run(ctx context.Context, _ *console.Console) error {
	return queue.DispatchSync(ctx, jobs.SyncNews{})
}

type SyncTle struct{}

func (*SyncTle) Name() string        { return "tle:sync" }
func (*SyncTle) Description() string { return "Pull the ISS orbital elements from CelesTrak" }

func (*SyncTle) Run(ctx context.Context, _ *console.Console) error {
	return queue.DispatchSync(ctx, jobs.SyncTle{})
}
