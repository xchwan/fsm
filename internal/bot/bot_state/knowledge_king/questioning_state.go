package knowledge_king

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot/bot_data"
	"github.com/xchwan/fsm/internal/bot/bot_state"
	"github.com/xchwan/fsm/internal/bot/bot_state_setup"
)

type questioningState struct{ knowledgeKingState }

func (h questioningState) OnMessage(b bot_state.BotContext, authorID, content string, tags []string) []string {
	lines := []string{bot_data.FormatChat(authorID, content, tags)}
	if bot_state.ContainsBot(tags) && content == "king-stop" && b.PlatformMemberIsAdmin(authorID) {
		b.ResetToNormal()
		return lines
	}
	if !bot_state.ContainsBot(tags) || !h.data.IsCorrectAnswer(content) {
		return lines
	}

	h.data.Scores[authorID]++
	lines = append(lines, fmt.Sprintf("🤖: Congrats! you got the answer! @%s", authorID))
	h.data.QuestionIndex++
	if h.data.QuestionIndex >= len(h.data.Questions) {
		lines = append(lines, h.enterThanksForJoining(b)...)
		return lines
	}

	lines = append(lines, h.askCurrentQuestion()...)
	return lines
}

func (h questioningState) OnElapsed(b bot_state.BotContext, amount int, unit string) []string {
	lines := []string{bot_data.FormatElapsed(amount, unit)}
	h.data.ElapsedSecs += toSeconds(amount, unit)
	if h.data.ElapsedSecs >= 3600 {
		lines = append(lines, h.enterThanksForJoining(b)...)
	}
	return lines
}

func (h questioningState) askCurrentQuestion() []string {
	q := h.data.CurrentQuestion()
	return []string{fmt.Sprintf("🤖: %d. %s", h.data.QuestionIndex, q.Prompt)}
}

func (h questioningState) enterThanksForJoining(b bot_state.BotContext) []string {
	b.Transition(b.State(bot_state_setup.KnowledgeKingGroup, bot_state_setup.KnowledgeKingThanksForJoiningState))
	announcement := h.data.WinnerAnnouncement()
	if !b.BroadcastActive() {
		return []string{
			"🤖 go broadcasting...",
			fmt.Sprintf("🤖 speaking: %s", announcement),
			"🤖 stop broadcasting...",
		}
	}
	return []string{fmt.Sprintf("🤖: %s", announcement)}
}
