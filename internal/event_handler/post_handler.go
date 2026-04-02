package event_handler

import "github.com/xchwan/fsm/internal/event"

type postEventHandler struct{}

func (postEventHandler) CanHandle(evt event.Event) bool {
	_, ok := evt.(event.Post)
	return ok
}

func (postEventHandler) Handle(ctx RunnerContext, evt event.Event) ([]string, error) {
	if err := ctx.EnsureStarted(); err != nil {
		return nil, err
	}

	e := evt.(event.Post)
	return ctx.CreatePost(e.ID, e.AuthorID, e.Title, e.Content, e.Tags)
}
