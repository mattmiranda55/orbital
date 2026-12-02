package pushkeys

import (
	"go.laravel.com/web"

	"app/services"
)

func Show(r *web.Request) *web.Response {
	return web.JSON(map[string]string{"public_key": services.From(r).VAPIDPublicKey})
}
