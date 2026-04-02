package event_handler

import "github.com/xchwan/fsm/internal/event"

type startedEventHandler struct{}

func (startedEventHandler) Handle(ctx RunnerContext, evt event.Event) ([]string, error) {
	e := evt.(event.Started)
	ctx.Start(e.Time, e.Quota)
	return nil, nil
}
