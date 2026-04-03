package bot_guard

type BroadcastActive struct{}

func (BroadcastActive) Allow(ctx GuardContext) bool {
	return ctx.BroadcastActive()
}
