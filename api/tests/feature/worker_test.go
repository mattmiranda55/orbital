package feature_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"

	"app/bootstrap"
	"app/models"
	"app/tests"
)

type panickingJob struct{}

func (panickingJob) Handle(ctx context.Context) error {
	panic("the job blew up")
}

type stuckJob struct{}

func (stuckJob) JobOptions() queue.Options {
	return queue.Options{Timeout: 200 * time.Millisecond}
}

func (stuckJob) Handle(ctx context.Context) error {
	<-ctx.Done()

	return ctx.Err()
}

type healthyJob struct{}

func (healthyJob) Handle(ctx context.Context) error {
	return models.PutSnapshot(ctx, "worker", map[string]bool{"ran": true})
}

// The container restarts this port fixes came from the PHP worker exiting on a timeout; these must only fail the job.
func TestTheWorkerOutlivesJobsThatPanicOrTimeOut(t *testing.T) {
	options := bootstrap.Options()
	options.Jobs = append(options.Jobs, panickingJob{}, stuckJob{}, healthyJob{})
	client := tests.WithOptions(t, options, laraveltest.Queue("database"))

	for _, job := range []any{panickingJob{}, stuckJob{}, healthyJob{}} {
		if _, err := queue.Dispatch(client.Context(), job); err != nil {
			t.Fatal(err)
		}
	}

	client.Command("queue:work --stop-when-empty").AssertSuccessful()

	client.AssertDatabaseCount("jobs", 0)
	client.AssertDatabaseCount("failed_jobs", 2)
	client.AssertDatabaseHas("snapshots", db.Values{"key": "worker"})
}
