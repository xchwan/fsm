package event_handler

import "github.com/xchwan/fsm/internal/event"

type speakEventHandler struct{}

func (speakEventHandler) Handle(ctx RunnerContext, evt event.Event) ([]string, error) {
	if err := ctx.EnsureStarted(); err != nil {
		return nil, err
	}

	e := evt.(event.Speak)
	return ctx.Speak(e.SpeakerID, e.Content)
}
