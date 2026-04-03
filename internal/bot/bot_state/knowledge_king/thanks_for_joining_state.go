package knowledge_king

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot/bot_data"
	"github.com/xchwan/fsm/internal/bot/bot_state"
	"github.com/xchwan/fsm/internal/bot/bot_state_setup"
)

type thanksForJoiningState struct{ knowledgeKingState }

func (h thanksForJoiningState) OnMessage(b bot_state.BotContext, authorID, content string, tags []string) []string {
	lines := []string{bot_data.FormatChat(authorID, content, tags)}
	if bot_state.ContainsBot(tags) && content == "play again" && b.ConsumeQuota(5) {
		lines = append(lines, "🤖: KnowledgeKing is gonna start again!")
		b.Transition(b.State(bot_state_setup.KnowledgeKingGroup, bot_state_setup.KnowledgeKingQuestioningState))
		q := h.data.CurrentQuestion()
		lines = append(lines, fmt.Sprintf("🤖: %d. %s", h.data.QuestionIndex, q.Prompt))
	}
	return lines
}

func (h thanksForJoiningState) OnElapsed(b bot_state.BotContext, amount int, unit string) []string {
	lines := []string{bot_data.FormatElapsed(amount, unit)}
	h.data.ElapsedSecs += toSeconds(amount, unit)
	if h.data.ElapsedSecs >= 20 {
		b.ResetToNormal()
	}
	return lines
}
