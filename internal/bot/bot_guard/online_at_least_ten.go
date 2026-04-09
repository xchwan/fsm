package bot_guard

type onlineCounter interface{ OnlineCount() int }

type OnlineAtLeastTen struct{}

func (OnlineAtLeastTen) Allow(ctx any) bool {
	return ctx.(onlineCounter).OnlineCount() >= 10
}
