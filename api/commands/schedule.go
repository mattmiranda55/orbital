package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"

	"app/jobs"
	"app/models"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	// LL2 free tier is 15 requests an hour: page 1 every 15 min, station 2, and the ~4-page full sweep only every 6 hours so retries still fit
	s.Job(jobs.SyncUpcomingLaunches{FullSweep: false}).Name("sync-upcoming-launches").EveryFifteenMinutes()
	s.Job(jobs.SyncUpcomingLaunches{FullSweep: true}).Name("sync-upcoming-launches-full").Cron("7 */6 * * *")
	s.Job(jobs.SyncStation{}).Cron("5,35 * * * *")
	s.Job(jobs.SyncNews{}).Cron("10,25,40,55 * * * *")
	// CelesTrak updates GP data about every 2 hours and blocks clients that re-download it more often
	s.Job(jobs.SyncTle{}).Cron("20 */4 * * *")
	s.Command("thumbs:prune").DailyAt("04:30")
	s.Job(jobs.SendLaunchReminders{}).EveryMinute()
	s.Call("prune-push-deliveries", PrunePushDeliveries).DailyAt("04:40")
}

func PrunePushDeliveries(ctx context.Context) error {
	return models.PruneDeliveries(ctx, 60*24*time.Hour)
}
