package guard

type Context interface {
	OnlineCount() int
	BroadcastActive() bool
}

type Guard interface {
	Allow(Context) bool
}
