package bot

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state_setup"
)

type questioningHandler struct{ baseHandler }
type thanksForJoiningHandler struct{ baseHandler }

func registerKnowledgeHandlers(setup *bot_state_setup.Setup, handlers map[*bot_state_setup.State]stateHandler) {
	handlers[setup.State(bot_state_setup.KnowledgeGroup, bot_state_setup.KnowledgeQuestioningState)] = questioningHandler{}
	handlers[setup.State(bot_state_setup.KnowledgeGroup, bot_state_setup.KnowledgeThanksForJoiningState)] = thanksForJoiningHandler{}
}

func (h questioningHandler) OnMessage(b *Bot, authorID, content string, tags []string) []string {
	lines := []string{bot_data.FormatChat(authorID, content, tags)}
	if containsBot(tags) && content == "king-stop" && b.platformMemberIsAdmin(authorID) {
		b.resetToNormal()
		return lines
	}
	if !containsBot(tags) || !b.isCorrectAnswer(content) {
		return lines
	}

	b.stateData.Knowledge.Scores[authorID]++
	lines = append(lines, fmt.Sprintf("🤖: Congrats! you got the answer! @%s", authorID))
	b.stateData.Knowledge.QuestionIndex++
	if b.stateData.Knowledge.QuestionIndex >= len(b.stateData.Knowledge.Questions) {
		lines = append(lines, b.enterThanksForJoining()...)
		return lines
	}

	lines = append(lines, b.askCurrentQuestion()...)
	return lines
}

func (h questioningHandler) OnElapsed(b *Bot, amount int, unit string) []string {
	lines := []string{bot_data.FormatElapsed(amount, unit)}
	b.stateData.Knowledge.ElapsedSecs += toSeconds(amount, unit)
	if b.stateData.Knowledge.ElapsedSecs >= 3600 {
		lines = append(lines, b.enterThanksForJoining()...)
	}
	return lines
}

func (h thanksForJoiningHandler) OnMessage(b *Bot, authorID, content string, tags []string) []string {
	lines := []string{bot_data.FormatChat(authorID, content, tags)}
	if containsBot(tags) && content == "play again" && b.consumeQuota(5) {
		lines = append(lines, "🤖: KnowledgeKing is gonna start again!")
		b.transition(b.setup.State(bot_state_setup.KnowledgeGroup, bot_state_setup.KnowledgeQuestioningState))
		lines = append(lines, b.askCurrentQuestion()...)
	}
	return lines
}

func (h thanksForJoiningHandler) OnElapsed(b *Bot, amount int, unit string) []string {
	lines := []string{bot_data.FormatElapsed(amount, unit)}
	b.stateData.Knowledge.ElapsedSecs += toSeconds(amount, unit)
	if b.stateData.Knowledge.ElapsedSecs >= 20 {
		b.resetToNormal()
	}
	return lines
}
