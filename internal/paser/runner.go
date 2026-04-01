package paser

import (
	"fmt"
	"io"

	"github.com/xchwan/fsm/internal/bot"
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
		createdState: createdState,
		runningState: runningState,
		endedState:   endedState,
	}
}

func (r *Runner) Apply(event Event) error {
	if r.machine.IsIn(r.endedState) {
		return fmt.Errorf("runner already ended")
	}

	switch e := event.(type) {
	case StartedEvent:
		r.machine.TransitionTo(nil, r.runningState)
		r.time = e.Time
		r.quota = e.Quota
		r.bot.SetQuota(e.Quota)
		return nil
	case EndEvent:
		r.machine.TransitionTo(nil, r.endedState)
		return nil
	}

	if !r.machine.IsIn(r.runningState) {
		return fmt.Errorf("runner is not started")
	}

	switch e := event.(type) {
	case LoginEvent:
		if _, exists := r.platform.Member(e.UserID); !exists {
			if _, err := r.platform.AddMember(e.UserID, e.IsAdmin); err != nil {
				return err
			}
		}
		if err := r.platform.Login(e.UserID); err != nil {
			return err
		}
		return r.writeLines(r.bot.OnLogin(e.UserID))
	case LogoutEvent:
		if err := r.platform.Logout(e.UserID); err != nil {
			return err
		}
		return r.writeLines(r.bot.OnLogout(e.UserID))
	case MessageEvent:
		if err := r.platform.ChatRoom().SendMessage(e.AuthorID, e.Content, e.Tags); err != nil {
			return err
		}
		return r.writeLines(r.bot.OnMessage(e.AuthorID, e.Content, e.Tags))
	case PostEvent:
		if err := r.platform.Forum().CreatePost(e.ID, e.AuthorID, e.Title, e.Content, e.Tags); err != nil {
			return err
		}
		return r.writeLines(r.bot.OnPost(e.ID, e.AuthorID, e.Title, e.Content, e.Tags))
	case ElapsedEvent:
		return r.writeLines(r.bot.OnElapsed(e.Amount, e.Unit))
	case GoBroadcastingEvent:
		if err := r.platform.Broadcast().GoBroadcasting(e.SpeakerID); err != nil {
			return err
		}
		return r.writeLines(r.bot.OnGoBroadcasting(e.SpeakerID))
	case StopBroadcastingEvent:
		if err := r.platform.Broadcast().StopBroadcasting(e.SpeakerID); err != nil {
			return err
		}
		return r.writeLines(r.bot.OnStopBroadcasting(e.SpeakerID))
	case SpeakEvent:
		if err := r.platform.Broadcast().Speak(e.SpeakerID, e.Content); err != nil {
			return err
		}
		return r.writeLines(r.bot.OnSpeak(e.SpeakerID, e.Content))
	default:
		return fmt.Errorf("unsupported event type %T", event)
	}
}

func (r *Runner) LoggedInCount() int {
	return r.platform.LoggedInCount()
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
