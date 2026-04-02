package event_handler

import "github.com/xchwan/fsm/internal/event"

type startedEventHandler struct{}

func (startedEventHandler) CanHandle(evt event.Event) bool {
	_, ok := evt.(event.Started)
	return ok
}

func (startedEventHandler) Handle(ctx RunnerContext, evt event.Event) ([]string, error) {
	e := evt.(event.Started)
	ctx.Start(e.Time, e.Quota)
	return nil, nil
}
