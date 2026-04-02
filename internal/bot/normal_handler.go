package bot

import (
	"fmt"
	"strings"

	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state_setup"
)

type defaultConversationHandler struct{ baseHandler }
type interactingHandler struct{ baseHandler }

func registerNormalHandlers(setup *bot_state_setup.Setup, handlers map[*bot_state_setup.State]stateHandler) {
	handlers[setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalDefaultConversationState)] = defaultConversationHandler{}
	handlers[setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalInteractingState)] = interactingHandler{}
}

func (h defaultConversationHandler) OnLogin(b *Bot, userID string) []string {
	_ = userID
	b.refreshNormalMode()
	return nil
}

func (h defaultConversationHandler) OnLogout(b *Bot, userID string) []string {
	_ = userID
	b.refreshNormalMode()
	return nil
}

func (h defaultConversationHandler) OnMessage(b *Bot, authorID, content string, tags []string) []string {
	lines := []string{
		bot_data.FormatChat(authorID, content, tags),
		fmt.Sprintf("🤖: %s @%s", b.nextDefaultReply(), authorID),
	}
	if !containsBot(tags) {
		return lines
	}

	switch {
	case content == "king" && b.platformMemberIsAdmin(authorID) && b.consumeQuota(5):
		lines = append(lines, b.enterKnowledgeKing()...)
	case content == "record" && b.consumeQuota(3):
		b.stateData.Record.RecorderID = authorID
		if b.platform.Broadcast().ActiveSpeaker() != "" {
			b.transition(b.setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordRecordingState))
		} else {
			b.transition(b.setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordWaitingState))
		}
	}

	return lines
}

func (h defaultConversationHandler) OnPost(_ *Bot, id, authorID, title, content string, tags []string) []string {
	lines := []string{bot_data.FormatPost(authorID, title, content, tags)}
	lines = append(lines, fmt.Sprintf("🤖 comment in post %s: Nice post @%s", id, authorID))
	return lines
}

func (h interactingHandler) OnLogin(b *Bot, userID string) []string {
	_ = userID
	b.refreshNormalMode()
	return nil
}

func (h interactingHandler) OnLogout(b *Bot, userID string) []string {
	_ = userID
	b.refreshNormalMode()
	return nil
}

func (h interactingHandler) OnMessage(b *Bot, authorID, content string, tags []string) []string {
	lines := []string{
		bot_data.FormatChat(authorID, content, tags),
		fmt.Sprintf("🤖: %s @%s", b.nextInteractingReply(), authorID),
	}
	if !containsBot(tags) {
		return lines
	}

	switch {
	case content == "king" && b.platformMemberIsAdmin(authorID) && b.consumeQuota(5):
		lines = append(lines, b.enterKnowledgeKing()...)
	case content == "record" && b.consumeQuota(3):
		b.stateData.Record.RecorderID = authorID
		if b.platform.Broadcast().ActiveSpeaker() != "" {
			b.transition(b.setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordRecordingState))
		} else {
			b.transition(b.setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordWaitingState))
		}
	}

	return lines
}

func (h interactingHandler) OnPost(b *Bot, id, authorID, title, content string, tags []string) []string {
	lines := []string{bot_data.FormatPost(authorID, title, content, tags)}
	mentions := append([]string{"@bot"}, b.onlineMentions()...)
	lines = append(lines, fmt.Sprintf("🤖 comment in post %s: How do you guys think about it? %s", id, strings.Join(mentions, ", ")))
	return lines
}
