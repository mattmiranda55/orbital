package pushsubscriptions

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// NewSubscription is the browser's PushSubscription.toJSON() plus the encoding from PushManager.supportedContentEncodings.
type NewSubscription struct {
	Endpoint        string `json:"endpoint"`
	Keys            Keys   `json:"keys"`
	ContentEncoding string `json:"content_encoding"`
	Timezone        string `json:"timezone"`
}

func (f *NewSubscription) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Endpoint, rule.Required, rule.URLSchemes("https")),
		rule.Field(&f.ContentEncoding, rule.Required, rule.In("aes128gcm", "aesgcm")),
		rule.Field(&f.Timezone, rule.Required, rule.Timezone),
	)
}

type Keys struct {
	P256dh string `json:"p256dh"`
	Auth   string `json:"auth"`
}

func (k *Keys) Rules() validation.Rules {
	return validation.For(k,
		rule.Field(&k.P256dh, rule.Required),
		rule.Field(&k.Auth, rule.Required),
	)
}

type PreferencesUpdate struct {
	Endpoint    string      `json:"endpoint"`
	Timezone    string      `json:"timezone"`
	Preferences Preferences `json:"preferences"`
}

func (f *PreferencesUpdate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Endpoint, rule.Required),
		rule.Field(&f.Timezone, rule.Required, rule.Timezone),
		rule.Field(&f.Preferences, rule.Required),
	)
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

func (p *Preferences) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Reminder, rule.Required, rule.In(0, 10, 30, 60, 1440)),
		rule.Field(&p.Liftoff, rule.Required),
		rule.Field(&p.Result, rule.Required),
		rule.Field(&p.Schedule, rule.Required),
		rule.Field(&p.Docking, rule.Required),
		rule.Field(&p.MutedProviders, rule.Present),
		rule.Field(&p.Quiet, rule.Required),
	)
}

type Quiet struct {
	Enabled bool   `json:"enabled"`
	Start   string `json:"start"`
	End     string `json:"end"`
}

func (q *Quiet) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Enabled, rule.Required),
		rule.Field(&q.Start, rule.Required, rule.DateFormat("15:04")),
		rule.Field(&q.End, rule.Required, rule.DateFormat("15:04"), rule.Different(&q.Start)),
	)
}

// Store answers with the saved preferences, which a new subscription takes from the column's default.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewSubscription]()
	if err != nil {
		return web.Fail(err)
	}

	subscription, _, err := model.UpdateOrCreate[models.PushSubscription](r,
		db.Values{"endpoint": form.Endpoint},
		db.Values{
			"public_key":       form.Keys.P256dh,
			"auth_token":       form.Keys.Auth,
			"content_encoding": form.ContentEncoding,
			"timezone":         form.Timezone,
		},
	)
	if err != nil {
		return web.Fail(err)
	}
	stored, err := model.Fresh(r, &subscription)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"preferences": stored.Preferences.V})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[PreferencesUpdate]()
	if err != nil {
		return web.Fail(err)
	}

	subscription, err := model.Query[models.PushSubscription]().WhereEq("endpoint", form.Endpoint).First(r)
	if err != nil {
		return web.Fail(err)
	}

	preferences := models.Preferences{
		Reminder:       form.Preferences.Reminder,
		Liftoff:        form.Preferences.Liftoff,
		Result:         form.Preferences.Result,
		Schedule:       form.Preferences.Schedule,
		Docking:        form.Preferences.Docking,
		MutedProviders: form.Preferences.MutedProviders,
		Quiet:          models.Quiet(form.Preferences.Quiet),
	}
	if preferences.MutedProviders == nil {
		preferences.MutedProviders = []int64{}
	}
	err = model.Update(r, &subscription, db.Values{
		"preferences": db.JSON[models.Preferences]{V: preferences},
		"timezone":    form.Timezone,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"preferences": subscription.Preferences.V})
}

type Unsubscribe struct {
	Endpoint string `json:"endpoint"`
}

func (f *Unsubscribe) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Endpoint, rule.Required))
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Unsubscribe]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.PushSubscription]().WhereEq("endpoint", form.Endpoint).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
