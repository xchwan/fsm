package event_handler

import "github.com/xchwan/fsm/internal/event"

type elapsedEventHandler struct{}

func (elapsedEventHandler) CanHandle(evt event.Event) bool {
	_, ok := evt.(event.Elapsed)
	return ok
}

func (elapsedEventHandler) Handle(ctx RunnerContext, evt event.Event) ([]string, error) {
	if err := ctx.EnsureStarted(); err != nil {
		return nil, err
	}

	e := evt.(event.Elapsed)
	return ctx.Elapsed(e.Amount, e.Unit)
}
