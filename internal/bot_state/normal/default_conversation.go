package normal

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state"
)

type defaultConversationHandler struct{ normalHandler }

func (h defaultConversationHandler) OnMessage(b bot_state.BotContext, authorID, content string, tags []string) []string {
	lines := []string{
		bot_data.FormatChat(authorID, content, tags),
		fmt.Sprintf("🤖: %s @%s", h.data.NextDefaultReply(), authorID),
	}
	if !bot_state.ContainsBot(tags) {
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

func (h defaultConversationHandler) OnPost(_ bot_state.BotContext, id, authorID, title, content string, tags []string) []string {
	lines := []string{bot_data.FormatPost(authorID, title, content, tags)}
	lines = append(lines, fmt.Sprintf("🤖 comment in post %s: Nice post @%s", id, authorID))
	return lines
}
