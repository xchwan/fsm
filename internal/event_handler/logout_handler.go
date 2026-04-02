package event_handler

import "github.com/xchwan/fsm/internal/event"

type logoutEventHandler struct{}

func (logoutEventHandler) Handle(ctx RunnerContext, evt event.Event) ([]string, error) {
	if err := ctx.EnsureStarted(); err != nil {
		return nil, err
	}

	e := evt.(event.Logout)
	return ctx.Logout(e.UserID)
}
