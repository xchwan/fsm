package event_handler

import "github.com/xchwan/fsm/internal/event"

type loginEventHandler struct{}

func (loginEventHandler) Handle(ctx RunnerContext, evt event.Event) ([]string, error) {
	if err := ctx.EnsureStarted(); err != nil {
		return nil, err
	}

	e := evt.(event.Login)
	if err := ctx.EnsureMember(e.UserID, e.IsAdmin); err != nil {
		return nil, err
	}
	return ctx.Login(e.UserID)
}
