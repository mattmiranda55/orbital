package jobs

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/humanize"
	"app/models"
)

type SendLaunchReminders struct{}

func (SendLaunchReminders) JobOptions() queue.Options {
	return queue.Options{Queue: "push", Timeout: time.Minute}
}

func (SendLaunchReminders) Middleware() []queue.Middleware {
	return []queue.Middleware{WithoutOverlapping("send-launch-reminders", time.Minute)}
}

func (SendLaunchReminders) Handle(ctx context.Context) error {
	all, err := model.Query[models.PushSubscription]().Get(ctx)
	if err != nil {
		return err
	}

	var subscriptions []models.PushSubscription
	longest := 0
	for _, subscription := range all {
		if subscription.Preferences.V.Reminder <= 0 {
			continue
		}
		quiet, err := subscription.IsQuietNow(ctx)
		if err != nil {
			return err
		}
		if !quiet {
			subscriptions = append(subscriptions, subscription)
			longest = max(longest, subscription.Preferences.V.Reminder)
		}
	}
	if len(subscriptions) == 0 {
		return nil
	}

	now := date.Now(ctx).UTC()
	rows, err := model.Query[models.Launch]().
		WhereEq("in_schedule", true).
		WhereBetween("net", now, now.Add(time.Duration(longest)*time.Minute)).
		Get(ctx)
	if err != nil {
		return err
	}

	// a reminder is only worth sending when LL2 has the time to the minute and the launch is still on
	var launches []models.Launch
	for _, launch := range rows {
		data := launch.Data.V
		precise := data.NetPrecision != nil && slices.Contains([]string{"Second", "Minute"}, *data.NetPrecision)
		if precise && slices.Contains([]string{"Go", "TBC"}, data.Status.Abbrev) {
			launches = append(launches, launch)
		}
	}

	for _, subscription := range subscriptions {
		for _, launch := range launches {
			data := launch.Data.V
			// keyed on the NET so a slipped launch gets a fresh reminder
			key := launch.ID + ":reminder:" + data.Net

			if launch.Net.After(now.Add(time.Duration(subscription.Preferences.V.Reminder)*time.Minute)) || !subscription.Wants("reminder", &data.Provider.ID) {
				continue
			}
			sent, err := models.HasDelivery(ctx, subscription.ID, key)
			if err != nil {
				return err
			}
			if sent {
				continue
			}

			net, err := data.NetTime()
			if err != nil {
				return err
			}

			_, err = queue.Dispatch(ctx, SendPush{
				Kind:           new("reminder"),
				Key:            key,
				Title:          data.Name,
				Body:           data.Rocket + " launches in " + humanize.Between(now, net) + ".",
				URL:            "/launch/" + launch.ID,
				Tag:            "launch-" + launch.ID,
				ProviderID:     &data.Provider.ID,
				SubscriptionID: &subscription.ID,
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}
