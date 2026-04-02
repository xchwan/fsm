package event_handler

import "github.com/xchwan/fsm/internal/event"

type messageEventHandler struct{}

func (messageEventHandler) CanHandle(evt event.Event) bool {
	_, ok := evt.(event.Message)
	return ok
}

func (messageEventHandler) Handle(ctx RunnerContext, evt event.Event) ([]string, error) {
	if err := ctx.EnsureStarted(); err != nil {
		return nil, err
	}

	e := evt.(event.Message)
	return ctx.SendMessage(e.AuthorID, e.Content, e.Tags)
}
