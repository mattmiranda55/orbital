package commands

import (
	"context"
	"fmt"

	"github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/queue"

	"app/jobs"
)

type PushVapid struct{}

func (*PushVapid) Name() string { return "push:vapid" }
func (*PushVapid) Description() string {
	return "Generate a VAPID key pair for web push; paste both lines into .env"
}

func (*PushVapid) Run(ctx context.Context, c *console.Console) error {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return err
	}
	c.Line("VAPID_PUBLIC_KEY=" + public)
	c.Line("VAPID_PRIVATE_KEY=" + private)

	return nil
}

type PushTest struct{}

func (*PushTest) Name() string        { return "push:test" }
func (*PushTest) Description() string { return "Send a test notification to every subscribed device" }

func (*PushTest) Run(ctx context.Context, c *console.Console) error {
	return queue.DispatchSync(ctx, jobs.SendPush{
		Key:   fmt.Sprintf("test:%d", date.Now(ctx).Unix()),
		Title: "Orbital",
		Body:  "Test notification from the launch tracker.",
		URL:   "/tabs/launches",
		Tag:   "test",
	})
}
