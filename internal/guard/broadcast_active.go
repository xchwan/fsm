package guard

type BroadcastActive struct{}

func (BroadcastActive) Allow(ctx Context) bool {
	return ctx.BroadcastActive()
}
