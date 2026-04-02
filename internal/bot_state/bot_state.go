package bot_state

import (
	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state_setup"
)

// BotContext exposes only cross-state coordination and platform operations.
// State-specific data is injected directly into each handler.
type BotContext interface {
	PlatformMemberIsAdmin(userID string) bool
	ConsumeQuota(cost int) bool
	BroadcastActive() bool
	OnlineMentions() []string
	Transition(target *bot_state_setup.State)
	State(group string, path ...string) *bot_state_setup.State
	Dispatch(eventType bot_state_setup.EventType)
	RefreshNormalMode()
	ResetToNormal()
	EnterKnowledgeKing() []string
	StartRecording(authorID string)
}

type StateHandler interface {
	OnLogin(b BotContext, userID string) []string
	OnLogout(b BotContext, userID string) []string
	OnMessage(b BotContext, authorID, content string, tags []string) []string
	OnPost(b BotContext, id, authorID, title, content string, tags []string) []string
	OnGoBroadcasting(b BotContext, speakerID string) []string
	OnSpeak(b BotContext, speakerID, content string) []string
	OnStopBroadcasting(b BotContext, speakerID string) []string
	OnElapsed(b BotContext, amount int, unit string) []string
}

type BaseHandler struct{}

func (h BaseHandler) OnLogin(_ BotContext, _ string) []string  { return nil }
func (h BaseHandler) OnLogout(_ BotContext, _ string) []string { return nil }

func (h BaseHandler) OnMessage(_ BotContext, authorID, content string, tags []string) []string {
	return []string{bot_data.FormatChat(authorID, content, tags)}
}

func (h BaseHandler) OnPost(_ BotContext, _ string, authorID, title, content string, tags []string) []string {
	return []string{bot_data.FormatPost(authorID, title, content, tags)}
}

func (h BaseHandler) OnGoBroadcasting(_ BotContext, speakerID string) []string {
	return []string{bot_data.FormatBroadcastStart(speakerID)}
}

func (h BaseHandler) OnSpeak(_ BotContext, speakerID, content string) []string {
	return []string{bot_data.FormatSpeak(speakerID, content)}
}

func (h BaseHandler) OnStopBroadcasting(_ BotContext, speakerID string) []string {
	return []string{bot_data.FormatBroadcastStop(speakerID)}
}

func (h BaseHandler) OnElapsed(_ BotContext, amount int, unit string) []string {
	return []string{bot_data.FormatElapsed(amount, unit)}
}

func ContainsBot(tags []string) bool {
	for _, tag := range tags {
		if tag == "bot" {
			return true
		}
	}
	return false
}
