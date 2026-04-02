package event_handler

import "github.com/xchwan/fsm/internal/event"

type goBroadcastingEventHandler struct{}

func (goBroadcastingEventHandler) CanHandle(evt event.Event) bool {
	_, ok := evt.(event.GoBroadcasting)
	return ok
}

func (goBroadcastingEventHandler) Handle(ctx RunnerContext, evt event.Event) ([]string, error) {
	if err := ctx.EnsureStarted(); err != nil {
		return nil, err
	}

	e := evt.(event.GoBroadcasting)
	return ctx.GoBroadcasting(e.SpeakerID)
}
