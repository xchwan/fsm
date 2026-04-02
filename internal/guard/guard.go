package guard

type GuardContext interface {
	OnlineCount() int
	BroadcastActive() bool
}
