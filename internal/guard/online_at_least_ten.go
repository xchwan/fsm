package guard

type OnlineAtLeastTen struct{}

func (OnlineAtLeastTen) Allow(ctx Context) bool {
	return ctx.OnlineCount() >= 10
}
