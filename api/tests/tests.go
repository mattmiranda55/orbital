package tests

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	return WithOptions(t, bootstrap.Options(), with...)
}

// WithOptions builds a client from changed application options, such as extra jobs.
func WithOptions(t testing.TB, options laravel.Options, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "true",
			"APP_KEY":           "base64:dGVzdGluZy1rZXktdGVzdGluZy1rZXktdGVzdGluZzE=",
			"APP_URL":           "https://orbital.test",
			"DATABASE_URL":      "sqlite:storage/testing.sqlite",
			"CACHE_STORE":       "memory",
			"LOG_LEVEL":         "error",
			"OTEL_SDK_DISABLED": "true",
			"QUEUE_CONNECTION":  "sync",
			"SESSION_DRIVER":    "memory",
			"LL2_BASE_URL":      "https://ll2.test/2.3.0",
			"LL2_PROVIDER_IDS":  "121,141",
			"SNAPI_BASE_URL":    "https://snapi.test/v4",
			"CELESTRAK_GP_URL":  "https://celestrak.test/NORAD/elements/gp.php",
			"VAPID_SUBJECT":     "mailto:test@orbital.test",
			"VAPID_PUBLIC_KEY":  "replaced-by-push-tests",
			"VAPID_PRIVATE_KEY": "replaced-by-push-tests",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, options, with...)
}
