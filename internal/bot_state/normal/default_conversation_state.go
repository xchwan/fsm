package normal

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state_setup"
)

type defaultConversationState struct{ normalState }

func (h defaultConversationState) OnMessage(b bot_state_setup.BotContext, authorID, content string, tags []string) []string {
	lines := []string{
		bot_data.FormatChat(authorID, content, tags),
		fmt.Sprintf("🤖: %s @%s", h.data.NextDefaultReply(), authorID),
	}
	if !bot_state_setup.ContainsBot(tags) {
		return lines
	}

	switch {
	case content == "king" && b.PlatformMemberIsAdmin(authorID) && b.ConsumeQuota(5):
		lines = append(lines, b.EnterKnowledgeKing()...)
	case content == "record" && b.ConsumeQuota(3):
		b.StartRecording(authorID)
	}

	return lines
}

func (h defaultConversationState) OnPost(_ bot_state_setup.BotContext, id, authorID, title, content string, tags []string) []string {
	lines := []string{bot_data.FormatPost(authorID, title, content, tags)}
	lines = append(lines, fmt.Sprintf("🤖 comment in post %s: Nice post @%s", id, authorID))
	return lines
}
