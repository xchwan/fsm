package bot

import (
	"fmt"
	"strings"
)

type defaultConversationHandler struct{ baseHandler }
type interactingHandler struct{ baseHandler }

func registerNormalStates(r *stateRegistry) {
	r.addState(stateNormal, "", nil)
	r.addState(stateDefaultConversation, stateNormal, func() {
		r.bot.defaultReplyIndex = 0
	})
	r.addState(stateInteracting, stateNormal, func() {
		r.bot.interactReplyIndex = 0
	})
	r.addHandler(stateDefaultConversation, defaultConversationHandler{})
	r.addHandler(stateInteracting, interactingHandler{})
	r.addTransition(stateDefaultConversation, eventPresenceChanged, stateInteracting, func(b *Bot) bool {
		return b.onlineCount() >= 10
	})
	r.addTransition(stateInteracting, eventPresenceChanged, stateDefaultConversation, func(b *Bot) bool {
		return b.onlineCount() < 10
	})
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
		formatChat(authorID, content, tags),
		fmt.Sprintf("🤖: %s @%s", b.nextDefaultReply(), authorID),
	}
	if !containsBot(tags) {
		return lines
	}

	switch {
	case content == "king" && b.platformMemberIsAdmin(authorID) && b.consumeQuota(5):
		lines = append(lines, b.enterKnowledgeKing()...)
	case content == "record" && b.consumeQuota(3):
		b.recorderID = authorID
		if b.platform.Broadcast().ActiveSpeaker() != "" {
			b.transition(stateRecording)
		} else {
			b.transition(stateRecordWaiting)
		}
	}

	return lines
}

func (h defaultConversationHandler) OnPost(_ *Bot, id, authorID, title, content string, tags []string) []string {
	lines := []string{formatPost(authorID, title, content, tags)}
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
		formatChat(authorID, content, tags),
		fmt.Sprintf("🤖: %s @%s", b.nextInteractingReply(), authorID),
	}
	if !containsBot(tags) {
		return lines
	}

	switch {
	case content == "king" && b.platformMemberIsAdmin(authorID) && b.consumeQuota(5):
		lines = append(lines, b.enterKnowledgeKing()...)
	case content == "record" && b.consumeQuota(3):
		b.recorderID = authorID
		if b.platform.Broadcast().ActiveSpeaker() != "" {
			b.transition(stateRecording)
		} else {
			b.transition(stateRecordWaiting)
		}
	}

	return lines
}

func (h interactingHandler) OnPost(b *Bot, id, authorID, title, content string, tags []string) []string {
	lines := []string{formatPost(authorID, title, content, tags)}
	mentions := append([]string{"@bot"}, b.onlineMentions()...)
	lines = append(lines, fmt.Sprintf("🤖 comment in post %s: How do you guys think about it? %s", id, strings.Join(mentions, ", ")))
	return lines
}
