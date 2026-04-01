package guard

type OnlineBelowTen struct{}

func (OnlineBelowTen) Allow(ctx Context) bool {
	return ctx.OnlineCount() < 10
}
