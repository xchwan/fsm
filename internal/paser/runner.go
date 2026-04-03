package paser

import (
	"fmt"
	"io"

	"github.com/xchwan/fsm/internal/event"
	"github.com/xchwan/fsm/internal/event_handler"
	"github.com/xchwan/fsm/internal/platform"
)

type Runner struct {
	platform *platform.Platform
	writer   io.Writer
	quota    int
	time     string
	handlers event_handler.Registry

	started bool
	ended   bool
}

func NewRunner(writer io.Writer) *Runner {
	return &Runner{
		platform: platform.NewPlatform(),
		writer:   writer,
		handlers: event_handler.DefaultEventHandlers(),
	}
}

func (r *Runner) Apply(evt event.Event) error {
	if r.ended {
		return fmt.Errorf("runner already ended")
	}

	handler, ok := event_handler.Lookup(r.handlers, evt)
	if !ok {
		return fmt.Errorf("unsupported event type %T", evt)
	}

	lines, err := handler.Handle(r, evt)
	if err != nil {
		return err
	}
	return r.writeLines(lines)
}

func (r *Runner) Run(events []event.Event) error {
	for _, evt := range events {
		if err := r.Apply(evt); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) Start(time string, quota int) {
	r.started = true
	r.time = time
	r.quota = quota
	r.platform.SetQuota(quota)
}

func (r *Runner) End() {
	r.ended = true
}

func (r *Runner) EnsureStarted() error {
	if !r.started {
		return fmt.Errorf("runner is not started")
	}
	return nil
}

func (r *Runner) EnsureMember(userID string, isAdmin bool) error {
	return r.platform.EnsureMember(userID, isAdmin)
}

func (r *Runner) Login(userID string) ([]string, error) {
	return r.platform.Login(userID)
}

func (r *Runner) Logout(userID string) ([]string, error) {
	return r.platform.Logout(userID)
}

func (r *Runner) SendMessage(authorID, content string, tags []string) ([]string, error) {
	return r.platform.SendMessage(authorID, content, tags)
}

func (r *Runner) CreatePost(id, authorID, title, content string, tags []string) ([]string, error) {
	return r.platform.CreatePost(id, authorID, title, content, tags)
}

func (r *Runner) Elapsed(amount int, unit string) ([]string, error) {
	return r.platform.Elapsed(amount, unit)
}

func (r *Runner) GoBroadcasting(speakerID string) ([]string, error) {
	return r.platform.GoBroadcasting(speakerID)
}

func (r *Runner) StopBroadcasting(speakerID string) ([]string, error) {
	return r.platform.StopBroadcasting(speakerID)
}

func (r *Runner) Speak(speakerID, content string) ([]string, error) {
	return r.platform.Speak(speakerID, content)
}

func (r *Runner) writeLines(lines []string) error {
	if len(lines) == 0 || r.writer == nil {
		return nil
	}

	for _, line := range lines {
		if _, err := io.WriteString(r.writer, line+"\n"); err != nil {
			return err
		}
	}

	return nil
}
