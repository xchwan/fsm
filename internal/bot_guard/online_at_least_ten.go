package bot_guard

type OnlineAtLeastTen struct{}

func (OnlineAtLeastTen) Allow(ctx GuardContext) bool {
	return ctx.OnlineCount() >= 10
}
