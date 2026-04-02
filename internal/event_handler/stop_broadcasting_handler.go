package event_handler

import "github.com/xchwan/fsm/internal/event"

type stopBroadcastingEventHandler struct{}

func (stopBroadcastingEventHandler) Handle(ctx RunnerContext, evt event.Event) ([]string, error) {
	if err := ctx.EnsureStarted(); err != nil {
		return nil, err
	}

	e := evt.(event.StopBroadcasting)
	return ctx.StopBroadcasting(e.SpeakerID)
}
