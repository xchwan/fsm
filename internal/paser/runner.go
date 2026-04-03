package paser

import (
	"fmt"
	"io"

	"github.com/xchwan/fsm/internal/bot"
	"github.com/xchwan/fsm/internal/event"
	"github.com/xchwan/fsm/internal/event_handler"
	"github.com/xchwan/fsm/internal/platform"
)

type Runner struct {
	platform *platform.Platform
	bot      *bot.Bot
	writer   io.Writer
	quota    int
	time     string
	handlers event_handler.Registry

	started bool
	ended   bool
}

func NewRunner(writer io.Writer) *Runner {
	r := &Runner{
		platform: platform.NewPlatform(),
		writer:   writer,
		handlers: event_handler.DefaultEventHandlers(),
	}
	r.bot = bot.New(r, 0)
	return r
}

func (r *Runner) MemberIsAdmin(userID string) bool {
	member, ok := r.platform.Member(userID)
	return ok && member.IsAdmin()
}

func (r *Runner) BroadcastActive() bool {
	return r.platform.Broadcast().ActiveSpeaker() != ""
}

func (r *Runner) OnlineMentions() []string {
	mentions := []string{}
	for _, member := range r.platform.MembersInLoginOrder() {
		if member.IsLoggedIn() {
			mentions = append(mentions, "@"+member.ID())
		}
	}
	return mentions
}

func (r *Runner) OnlineCount() int {
	return r.platform.LoggedInCount() + 1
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

func (r *Runner) LoggedInCount() int {
	return r.platform.LoggedInCount()
}

func (r *Runner) Start(time string, quota int) {
	r.started = true
	r.time = time
	r.quota = quota
	r.bot.SetQuota(quota)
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
