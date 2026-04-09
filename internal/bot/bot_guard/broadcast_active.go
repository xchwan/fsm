package bot_guard

type broadcastChecker interface{ BroadcastActive() bool }

type BroadcastActive struct{}

func (BroadcastActive) Allow(ctx any) bool {
	return ctx.(broadcastChecker).BroadcastActive()
}
