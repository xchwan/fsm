package normal

import (
	"fmt"
	"strings"

	"github.com/xchwan/fsm/internal/bot/bot_data"
	"github.com/xchwan/fsm/internal/bot/bot_state"
)

type interactingState struct{ normalState }

func (h interactingState) OnMessage(b bot_state.BotContext, authorID, content string, tags []string) []string {
	lines := []string{
		bot_data.FormatChat(authorID, content, tags),
		fmt.Sprintf("🤖: %s @%s", h.data.NextInteractingReply(), authorID),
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

func (h interactingState) OnPost(b bot_state.BotContext, id, authorID, title, content string, tags []string) []string {
	lines := []string{bot_data.FormatPost(authorID, title, content, tags)}
	mentions := append([]string{"@bot"}, b.OnlineMentions()...)
	lines = append(lines, fmt.Sprintf("🤖 comment in post %s: How do you guys think about it? %s", id, strings.Join(mentions, ", ")))
	return lines
}
