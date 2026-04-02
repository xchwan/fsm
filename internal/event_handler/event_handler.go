package event_handler

import "github.com/xchwan/fsm/internal/event"

type RunnerContext interface {
	Start(time string, quota int)
	End()
	EnsureStarted() error
	EnsureMember(userID string, isAdmin bool) error
	Login(userID string) ([]string, error)
	Logout(userID string) ([]string, error)
	SendMessage(authorID, content string, tags []string) ([]string, error)
	CreatePost(id, authorID, title, content string, tags []string) ([]string, error)
	Elapsed(amount int, unit string) ([]string, error)
	GoBroadcasting(speakerID string) ([]string, error)
	StopBroadcasting(speakerID string) ([]string, error)
	Speak(speakerID, content string) ([]string, error)
}

type EventHandler interface {
	CanHandle(evt event.Event) bool
	Handle(ctx RunnerContext, evt event.Event) ([]string, error)
}

func DefaultEventHandlers() []EventHandler {
	return []EventHandler{
		startedEventHandler{},
		endEventHandler{},
		loginEventHandler{},
		logoutEventHandler{},
		messageEventHandler{},
		postEventHandler{},
		elapsedEventHandler{},
		goBroadcastingEventHandler{},
		stopBroadcastingEventHandler{},
		speakEventHandler{},
	}
}
