package paser

import (
	"fmt"

	"github.com/waterball/fsm/internal/platform"
)

type Runner struct {
	platform *platform.Platform
	quota    int
	time     string
}

func NewRunner() *Runner {
	return &Runner{
		platform: platform.NewPlatform(),
	}
}

func (r *Runner) Apply(event Event) error {
	switch e := event.(type) {
	case StartedEvent:
		r.time = e.Time
		r.quota = e.Quota
		return nil
	case LoginEvent:
		if _, exists := r.platform.Member(e.UserID); !exists {
			if _, err := r.platform.AddMember(e.UserID); err != nil {
				return err
			}
		}
		return r.platform.Login(e.UserID)
	case LogoutEvent:
		return r.platform.Logout(e.UserID)
	case MessageEvent:
		return nil
	case PostEvent:
		return nil
	case ElapsedEvent:
		return nil
	case GoBroadcastingEvent:
		return nil
	case StopBroadcastingEvent:
		return nil
	case SpeakEvent:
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
