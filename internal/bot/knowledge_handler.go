package bot

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot_state"
)

type questioningHandler struct{ baseHandler }
type thanksForJoiningHandler struct{ baseHandler }

func registerKnowledgeHandlers(handlers map[bot_state.ID]stateHandler) {
	handlers[bot_state.Questioning] = questioningHandler{}
	handlers[bot_state.ThanksForJoining] = thanksForJoiningHandler{}
}

func (h questioningHandler) OnMessage(b *Bot, authorID, content string, tags []string) []string {
	lines := []string{formatChat(authorID, content, tags)}
	if containsBot(tags) && content == "king-stop" && b.platformMemberIsAdmin(authorID) {
		b.resetToNormal()
		return lines
	}
	if !containsBot(tags) || !b.isCorrectAnswer(content) {
		return lines
	}

	b.scores[authorID]++
	lines = append(lines, fmt.Sprintf("🤖: Congrats! you got the answer! @%s", authorID))
	b.questionIndex++
	if b.questionIndex >= len(b.questions) {
		lines = append(lines, b.enterThanksForJoining()...)
		return lines
	}

	lines = append(lines, b.askCurrentQuestion()...)
	return lines
}

func (h questioningHandler) OnElapsed(b *Bot, amount int, unit string) []string {
	lines := []string{formatElapsed(amount, unit)}
	b.elapsedSecs += toSeconds(amount, unit)
	if b.elapsedSecs >= 3600 {
		lines = append(lines, b.enterThanksForJoining()...)
	}
	return lines
}

func (h thanksForJoiningHandler) OnMessage(b *Bot, authorID, content string, tags []string) []string {
	lines := []string{formatChat(authorID, content, tags)}
	if containsBot(tags) && content == "play again" && b.consumeQuota(5) {
		lines = append(lines, "🤖: KnowledgeKing is gonna start again!")
		b.transition(bot_state.Questioning)
		lines = append(lines, b.askCurrentQuestion()...)
	}
	return lines
}

func (h thanksForJoiningHandler) OnElapsed(b *Bot, amount int, unit string) []string {
	lines := []string{formatElapsed(amount, unit)}
	b.elapsedSecs += toSeconds(amount, unit)
	if b.elapsedSecs >= 20 {
		b.resetToNormal()
	}
	return lines
}
