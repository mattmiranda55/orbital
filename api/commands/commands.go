package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&SyncLaunches{},
	&SyncStation{},
	&SyncNews{},
	&SyncTle{},
	&PushVapid{},
	&PushTest{},
	&PruneThumbs{},
	&ResignThumbs{},
}
