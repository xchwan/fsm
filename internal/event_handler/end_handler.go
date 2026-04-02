package event_handler

import "github.com/xchwan/fsm/internal/event"

type endEventHandler struct{}

func (endEventHandler) CanHandle(evt event.Event) bool {
	_, ok := evt.(event.End)
	return ok
}

func (endEventHandler) Handle(ctx RunnerContext, _ event.Event) ([]string, error) {
	ctx.End()
	return nil, nil
}
