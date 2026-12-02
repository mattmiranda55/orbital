package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/launches"
	"app/handlers/launchhistory"
	"app/handlers/pushkeys"
	"app/handlers/pushsubscriptions"
	"app/handlers/snapshots"
	"app/handlers/thumbnails"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/launches", launches.Index).Name("launches.upcoming")
	route.Get("/launches/history", launchhistory.Index).Name("launches.history")
	route.Get("/station", snapshots.Show("station")).Name("station")
	route.Get("/news", snapshots.Show("news")).Name("news")
	route.Get("/tle", snapshots.Show("tle")).Name("tle")
	route.Get("/thumb", thumbnails.Show).Name("thumb")

	route.Get("/push/key", pushkeys.Show).Name("push.key")
	route.Post("/push/subscriptions", pushsubscriptions.Store).Name("push.subscribe").Middleware(middleware.ThrottlePerMinute(10))
	route.Patch("/push/subscriptions", pushsubscriptions.Update).Name("push.preferences").Middleware(middleware.ThrottlePerMinute(30))
	route.Delete("/push/subscriptions", pushsubscriptions.Destroy).Name("push.unsubscribe").Middleware(middleware.ThrottlePerMinute(10))
}
