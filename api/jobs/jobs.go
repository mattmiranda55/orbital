package jobs

var All = []any{
	SyncUpcomingLaunches{},
	SyncStation{},
	SyncNews{},
	SyncTle{},
	SendLaunchReminders{},
	SendPush{},
}
