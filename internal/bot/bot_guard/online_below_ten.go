package bot_guard

type OnlineBelowTen struct{}

func (OnlineBelowTen) Allow(ctx any) bool {
	return ctx.(onlineCounter).OnlineCount() < 10
}
