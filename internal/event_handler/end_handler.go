package event_handler

import "github.com/xchwan/fsm/internal/event"

type endEventHandler struct{}

func (endEventHandler) Handle(ctx RunnerContext, _ event.Event) ([]string, error) {
	ctx.End()
	return nil, nil
}
