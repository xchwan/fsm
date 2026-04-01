package paser

import (
	"fmt"
	"io"

	"github.com/xchwan/fsm/internal/bot"
	"github.com/xchwan/fsm/internal/event"
	"github.com/xchwan/fsm/internal/event_handler"
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/platform"
)

type runnerState struct {
	parent fsm.State
}

func (s *runnerState) Parent() fsm.State { return s.parent }
func (s *runnerState) Enter(_ any)       {}
func (s *runnerState) Exit(_ any)        {}

type Runner struct {
	platform *platform.Platform
	bot      *bot.Bot
	machine  *fsm.Facade
	writer   io.Writer
	quota    int
	time     string
	handlers []event_handler.EventHandler

	createdState *runnerState
	runningState *runnerState
	endedState   *runnerState
}

func NewRunner(writer io.Writer) *Runner {
	platform := platform.NewPlatform()
	createdState := &runnerState{}
	runningState := &runnerState{}
	endedState := &runnerState{}
	return &Runner{
		platform:     platform,
		bot:          bot.New(platform, 0),
		machine:      fsm.NewFacade(createdState),
		writer:       writer,
		handlers:     event_handler.DefaultEventHandlers(),
		createdState: createdState,
		runningState: runningState,
		endedState:   endedState,
	}
}

func (r *Runner) Apply(evt event.Event) error {
	if r.machine.IsIn(r.endedState) {
		return fmt.Errorf("runner already ended")
	}

	for _, handler := range r.handlers {
		if handler.CanHandle(evt) {
			lines, err := handler.Handle(r, evt)
			if err != nil {
				return err
			}
			return r.writeLines(lines)
		}
	}

	return fmt.Errorf("unsupported event type %T", evt)
}

func (r *Runner) Run(events []event.Event) error {
	for _, evt := range events {
		if err := r.Apply(evt); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) LoggedInCount() int {
	return r.platform.LoggedInCount()
}

func (r *Runner) Start(time string, quota int) {
	r.machine.TransitionTo(nil, r.runningState)
	r.time = time
	r.quota = quota
	r.bot.SetQuota(quota)
}

func (r *Runner) End() {
	r.machine.TransitionTo(nil, r.endedState)
}

func (r *Runner) EnsureStarted() error {
	if !r.machine.IsIn(r.runningState) {
		return fmt.Errorf("runner is not started")
	}
	return nil
}

func (r *Runner) EnsureMember(userID string, isAdmin bool) error {
	if _, exists := r.platform.Member(userID); exists {
		return nil
	}
	_, err := r.platform.AddMember(userID, isAdmin)
	return err
}

func (r *Runner) Login(userID string) ([]string, error) {
	if err := r.platform.Login(userID); err != nil {
		return nil, err
	}
	return r.bot.OnLogin(userID), nil
}

func (r *Runner) Logout(userID string) ([]string, error) {
	if err := r.platform.Logout(userID); err != nil {
		return nil, err
	}
	return r.bot.OnLogout(userID), nil
}

func (r *Runner) SendMessage(authorID, content string, tags []string) ([]string, error) {
	if err := r.platform.ChatRoom().SendMessage(authorID, content, tags); err != nil {
		return nil, err
	}
	return r.bot.OnMessage(authorID, content, tags), nil
}

func (r *Runner) CreatePost(id, authorID, title, content string, tags []string) ([]string, error) {
	if err := r.platform.Forum().CreatePost(id, authorID, title, content, tags); err != nil {
		return nil, err
	}
	return r.bot.OnPost(id, authorID, title, content, tags), nil
}

func (r *Runner) Elapsed(amount int, unit string) ([]string, error) {
	return r.bot.OnElapsed(amount, unit), nil
}

func (r *Runner) GoBroadcasting(speakerID string) ([]string, error) {
	if err := r.platform.Broadcast().GoBroadcasting(speakerID); err != nil {
		return nil, err
	}
	return r.bot.OnGoBroadcasting(speakerID), nil
}

func (r *Runner) StopBroadcasting(speakerID string) ([]string, error) {
	if err := r.platform.Broadcast().StopBroadcasting(speakerID); err != nil {
		return nil, err
	}
	return r.bot.OnStopBroadcasting(speakerID), nil
}

func (r *Runner) Speak(speakerID, content string) ([]string, error) {
	if err := r.platform.Broadcast().Speak(speakerID, content); err != nil {
		return nil, err
	}
	return r.bot.OnSpeak(speakerID, content), nil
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
