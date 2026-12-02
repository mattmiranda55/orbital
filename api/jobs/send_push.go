package jobs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
)

// SendPush gives each subscription Key at most once across syncs and retries; a shared Tag replaces the older notification, and a nil Kind ignores preferences.
type SendPush struct {
	Kind           *string
	Key            string
	Title          string
	Body           string
	URL            string
	Tag            string
	ProviderID     *int64
	SubscriptionID *int64
}

func (SendPush) JobOptions() queue.Options {
	return queue.Options{
		Queue:   "push",
		Tries:   3,
		Backoff: []time.Duration{30 * time.Second, 2 * time.Minute},
		Timeout: 2 * time.Minute,
	}
}

func (j SendPush) Handle(ctx context.Context) error {
	// iOS revokes subscriptions whose pushes show no notification, so the service worker displays every payload
	payload, err := json.Marshal(map[string]string{"title": j.Title, "body": j.Body, "url": j.URL, "tag": j.Tag})
	if err != nil {
		return err
	}

	subscriptions := model.Query[models.PushSubscription]()
	if j.SubscriptionID != nil {
		subscriptions = subscriptions.WhereEq("id", *j.SubscriptionID)
	}

	all, err := subscriptions.Get(ctx)
	if err != nil {
		return err
	}

	var failed []string
	for _, subscription := range all {
		wanted, err := j.wanted(ctx, subscription)
		if err != nil {
			return err
		}
		if !wanted {
			continue
		}

		claimed, err := models.ClaimDelivery(ctx, subscription.ID, j.Key)
		if err != nil {
			return err
		}
		if !claimed {
			continue
		}

		if reason := j.send(ctx, subscription, payload); reason != "" {
			// release the claim so the retry sends it again
			if err := models.ReleaseDelivery(ctx, subscription.ID, j.Key); err != nil {
				return err
			}
			failed = append(failed, reason)
		}
	}

	if len(failed) > 0 {
		return fmt.Errorf("web push failed for %s: %s", j.Key, strings.Join(failed, "; "))
	}

	return nil
}

func (j SendPush) wanted(ctx context.Context, subscription models.PushSubscription) (bool, error) {
	if j.Kind == nil {
		return true, nil
	}
	if !subscription.Wants(*j.Kind, j.ProviderID) {
		return false, nil
	}
	quiet, err := subscription.IsQuietNow(ctx)

	return !quiet, err
}

// send returns why the push failed, or "" once it is delivered or the subscription turns out to be gone.
func (j SendPush) send(ctx context.Context, subscription models.PushSubscription, payload []byte) string {
	vapid := services.From(ctx)
	res, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: subscription.Endpoint,
		Keys:     webpush.Keys{Auth: subscription.AuthToken, P256dh: subscription.PublicKey},
	}, &webpush.Options{
		// webpush-go adds the mailto: itself
		Subscriber:      strings.TrimPrefix(vapid.VAPIDSubject, "mailto:"),
		VAPIDPublicKey:  vapid.VAPIDPublicKey,
		VAPIDPrivateKey: vapid.VAPIDPrivateKey,
		TTL:             6 * 3600,
		HTTPClient:      pushClient{},
	})
	if err != nil {
		return fmt.Sprintf("%s: %v", subscription.Endpoint, err)
	}
	defer res.Body.Close()

	switch {
	// 404/410: the subscription is gone (e.g. the home screen icon was deleted)
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		if _, err := model.Query[models.PushSubscription]().WhereEq("endpoint", subscription.Endpoint).Delete(ctx); err != nil {
			return fmt.Sprintf("%s: %v", subscription.Endpoint, err)
		}
	case res.StatusCode >= 300:
		body, _ := io.ReadAll(res.Body)

		return fmt.Sprintf("%s: %d %s", subscription.Endpoint, res.StatusCode, strings.TrimSpace(string(body)))
	}

	return ""
}

// pushClient sends webpush-go's requests through Laravel's HTTP client, so tests can fake the push services.
type pushClient struct{}

func (pushClient) Do(req *http.Request) (*http.Response, error) {
	if req.Body == nil {
		return nil, errors.New("web push request has no body")
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	client := httpclient.Timeout(30*time.Second).Body(body, req.Header.Get("Content-Type"))
	for name := range req.Header {
		if name != "Content-Type" {
			client = client.Header(name, req.Header.Get(name))
		}
	}

	res, err := client.Send(req.Context(), req.Method, req.URL.String())
	if err != nil {
		return nil, err
	}

	return &http.Response{
		StatusCode: res.Status,
		Status:     http.StatusText(res.Status),
		Header:     res.Header,
		Body:       io.NopCloser(bytes.NewReader(res.Body)),
		Request:    req,
	}, nil
}
