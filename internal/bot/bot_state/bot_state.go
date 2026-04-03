package bot_state

import (
	"github.com/xchwan/fsm/internal/bot/bot_data"
	"github.com/xchwan/fsm/internal/fsm"
)

type State = fsm.StateNode
type EventType string

const (
	PresenceChanged  EventType = "presence-changed"
	BroadcastStarted EventType = "broadcast-started"
	BroadcastStopped EventType = "broadcast-stopped"
)

// BotContext exposes only cross-state coordination and platform operations.
// State-specific data is injected directly into each state.
type BotContext interface {
	PlatformMemberIsAdmin(userID string) bool
	ConsumeQuota(cost int) bool
	BroadcastActive() bool
	OnlineMentions() []string
	Transition(target *State)
	State(group string, path ...string) *State
	Dispatch(eventType EventType)
	RefreshNormalMode()
	ResetToNormal()
	EnterKnowledgeKing() []string
	StartRecording(authorID string)
}

type BotState interface {
	OnLogin(b BotContext, userID string) []string
	OnLogout(b BotContext, userID string) []string
	OnMessage(b BotContext, authorID, content string, tags []string) []string
	OnPost(b BotContext, id, authorID, title, content string, tags []string) []string
	OnGoBroadcasting(b BotContext, speakerID string) []string
	OnSpeak(b BotContext, speakerID, content string) []string
	OnStopBroadcasting(b BotContext, speakerID string) []string
	OnElapsed(b BotContext, amount int, unit string) []string
}

type BaseState struct{}

func (h BaseState) OnLogin(_ BotContext, _ string) []string  { return nil }
func (h BaseState) OnLogout(_ BotContext, _ string) []string { return nil }

func (h BaseState) OnMessage(_ BotContext, authorID, content string, tags []string) []string {
	return []string{bot_data.FormatChat(authorID, content, tags)}
}

func (h BaseState) OnPost(_ BotContext, _ string, authorID, title, content string, tags []string) []string {
	return []string{bot_data.FormatPost(authorID, title, content, tags)}
}

func (h BaseState) OnGoBroadcasting(_ BotContext, speakerID string) []string {
	return []string{bot_data.FormatBroadcastStart(speakerID)}
}

func (h BaseState) OnSpeak(_ BotContext, speakerID, content string) []string {
	return []string{bot_data.FormatSpeak(speakerID, content)}
}

func (h BaseState) OnStopBroadcasting(_ BotContext, speakerID string) []string {
	return []string{bot_data.FormatBroadcastStop(speakerID)}
}

func (h BaseState) OnElapsed(_ BotContext, amount int, unit string) []string {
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
