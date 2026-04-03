package bot_guard

type GuardContext interface {
	OnlineCount() int
	BroadcastActive() bool
}
