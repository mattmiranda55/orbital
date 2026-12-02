package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	LL2BaseURL      string
	LL2ProviderIDs  string
	SNAPIBaseURL    string
	CelesTrakGPURL  string
	VAPIDSubject    string
	VAPIDPublicKey  string
	VAPIDPrivateKey string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		LL2BaseURL:      env.Require("LL2_BASE_URL"),
		LL2ProviderIDs:  env.Require("LL2_PROVIDER_IDS"),
		SNAPIBaseURL:    env.Require("SNAPI_BASE_URL"),
		CelesTrakGPURL:  env.Require("CELESTRAK_GP_URL"),
		VAPIDSubject:    env.Require("VAPID_SUBJECT"),
		VAPIDPublicKey:  env.Require("VAPID_PUBLIC_KEY"),
		VAPIDPrivateKey: env.Require("VAPID_PRIVATE_KEY"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
