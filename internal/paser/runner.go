package paser

import (
	"fmt"
	"strings"

	"github.com/waterball/fsm/internal/bot"
	"github.com/waterball/fsm/internal/platform"
)

type Runner struct {
	platform *platform.Platform
	bot      *bot.Bot
	quota    int
	time     string
	outputs  []string
}

func NewRunner() *Runner {
	platform := platform.NewPlatform()
	return &Runner{
		platform: platform,
		bot:      bot.New(platform, 0),
	}
}

func (r *Runner) Apply(event Event) error {
	switch e := event.(type) {
	case StartedEvent:
		r.time = e.Time
		r.quota = e.Quota
		r.bot.SetQuota(e.Quota)
		return nil
	case LoginEvent:
		if _, exists := r.platform.Member(e.UserID); !exists {
			if _, err := r.platform.AddMember(e.UserID, e.IsAdmin); err != nil {
				return err
			}
		}
		if err := r.platform.Login(e.UserID); err != nil {
			return err
		}
		r.outputs = append(r.outputs, r.bot.OnLogin(e.UserID)...)
		return nil
	case LogoutEvent:
		if err := r.platform.Logout(e.UserID); err != nil {
			return err
		}
		r.outputs = append(r.outputs, r.bot.OnLogout(e.UserID)...)
		return nil
	case MessageEvent:
		if err := r.platform.ChatRoom().SendMessage(e.AuthorID, e.Content, e.Tags); err != nil {
			return err
		}
		r.outputs = append(r.outputs, r.bot.OnMessage(e.AuthorID, e.Content, e.Tags)...)
		return nil
	case PostEvent:
		if err := r.platform.Forum().CreatePost(e.ID, e.AuthorID, e.Title, e.Content, e.Tags); err != nil {
			return err
		}
		r.outputs = append(r.outputs, r.bot.OnPost(e.ID, e.AuthorID, e.Title, e.Content, e.Tags)...)
		return nil
	case ElapsedEvent:
		r.outputs = append(r.outputs, r.bot.OnElapsed(e.Amount, e.Unit)...)
		return nil
	case GoBroadcastingEvent:
		if err := r.platform.Broadcast().GoBroadcasting(e.SpeakerID); err != nil {
			return err
		}
		r.outputs = append(r.outputs, r.bot.OnGoBroadcasting(e.SpeakerID)...)
		return nil
	case StopBroadcastingEvent:
		if err := r.platform.Broadcast().StopBroadcasting(e.SpeakerID); err != nil {
			return err
		}
		r.outputs = append(r.outputs, r.bot.OnStopBroadcasting(e.SpeakerID)...)
		return nil
	case SpeakEvent:
		if err := r.platform.Broadcast().Speak(e.SpeakerID, e.Content); err != nil {
			return err
		}
		r.outputs = append(r.outputs, r.bot.OnSpeak(e.SpeakerID, e.Content)...)
		return nil
	case EndEvent:
		return nil
	default:
		return fmt.Errorf("unsupported event type %T", event)
	}
}

func (r *Runner) LoggedInCount() int {
	return r.platform.LoggedInCount()
}

func (r *Runner) Outputs() []string {
	var outputs []string
	for _, line := range r.outputs {
		parts := strings.Split(line, "\n")
		outputs = append(outputs, parts...)
	}
	return outputs
}
