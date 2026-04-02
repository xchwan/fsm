package event_handler

import (
	"reflect"

	"github.com/xchwan/fsm/internal/event"
)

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
	Handle(ctx RunnerContext, evt event.Event) ([]string, error)
}

type Registry map[reflect.Type]EventHandler

func DefaultEventHandlers() Registry {
	handlers := make(Registry)
	register(handlers, event.Started{}, startedEventHandler{})
	register(handlers, event.End{}, endEventHandler{})
	register(handlers, event.Login{}, loginEventHandler{})
	register(handlers, event.Logout{}, logoutEventHandler{})
	register(handlers, event.Message{}, messageEventHandler{})
	register(handlers, event.Post{}, postEventHandler{})
	register(handlers, event.Elapsed{}, elapsedEventHandler{})
	register(handlers, event.GoBroadcasting{}, goBroadcastingEventHandler{})
	register(handlers, event.StopBroadcasting{}, stopBroadcastingEventHandler{})
	register(handlers, event.Speak{}, speakEventHandler{})
	return handlers
}

func Lookup(registry Registry, evt event.Event) (EventHandler, bool) {
	handler, ok := registry[reflect.TypeOf(evt)]
	return handler, ok
}

func register(registry Registry, sample event.Event, handler EventHandler) {
	registry[reflect.TypeOf(sample)] = handler
}
