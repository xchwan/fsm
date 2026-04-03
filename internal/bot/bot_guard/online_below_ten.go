package bot_guard

type OnlineBelowTen struct{}

func (OnlineBelowTen) Allow(ctx GuardContext) bool {
	return ctx.OnlineCount() < 10
}
