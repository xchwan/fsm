package bot

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state_setup"
	"github.com/xchwan/fsm/internal/platform"
)

const BotID = "bot"

type Bot struct {
	platform  *platform.Platform
	setup     *bot_state_setup.Setup
	machine   bot_state_setup.Machine
	handlers  map[*bot_state_setup.State]stateHandler
	stateData *bot_data.Data
	quota     int
}

func New(platform *platform.Platform, quota int) *Bot {
	b := &Bot{
		platform:  platform,
		handlers:  make(map[*bot_state_setup.State]stateHandler),
		stateData: bot_data.NewData(),
		quota:     quota,
	}

	b.setup, b.machine = bot_state_setup.Build(b, bot_state_setup.Actions{
		Normal: bot_state_setup.NormalEnterActions{
			ResetDefaultReplyIndex: func() {
				b.stateData.Normal.ResetDefaultReplyIndex()
			},
			ResetInteractingReply: func() {
				b.stateData.Normal.ResetInteractingReply()
			},
		},
		Record: bot_state_setup.RecordEnterActions{
			ResetBuffer: func() {
				b.stateData.Record.Reset()
			},
		},
		Knowledge: bot_state_setup.KnowledgeEnterActions{
			ResetQuestioning: func() {
				b.stateData.Knowledge.ResetQuestioning()
			},
			ResetThanksForJoining: func() {
				b.stateData.Knowledge.ResetThanksForJoining()
			},
		},
	})
	for _, register := range []func(*bot_state_setup.Setup, map[*bot_state_setup.State]stateHandler){
		registerNormalHandlers,
		registerRecordHandlers,
		registerKnowledgeHandlers,
	} {
		register(b.setup, b.handlers)
	}
	b.machine.Start()
	b.refreshNormalMode()
	return b
}

func (b *Bot) SetQuota(quota int) {
	b.quota = quota
}

func (b *Bot) OnLogin(userID string) []string {
	return b.currentHandler().OnLogin(b, userID)
}

func (b *Bot) OnLogout(userID string) []string {
	return b.currentHandler().OnLogout(b, userID)
}

func (b *Bot) OnMessage(authorID, content string, tags []string) []string {
	return b.currentHandler().OnMessage(b, authorID, content, tags)
}

func (b *Bot) OnPost(id, authorID, title, content string, tags []string) []string {
	return b.currentHandler().OnPost(b, id, authorID, title, content, tags)
}

func (b *Bot) OnGoBroadcasting(speakerID string) []string {
	return b.currentHandler().OnGoBroadcasting(b, speakerID)
}

func (b *Bot) OnSpeak(speakerID, content string) []string {
	return b.currentHandler().OnSpeak(b, speakerID, content)
}

func (b *Bot) OnStopBroadcasting(speakerID string) []string {
	return b.currentHandler().OnStopBroadcasting(b, speakerID)
}

func (b *Bot) OnElapsed(amount int, unit string) []string {
	return b.currentHandler().OnElapsed(b, amount, unit)
}

func (b *Bot) enterKnowledgeKing() []string {
	b.transition(b.setup.State(bot_state_setup.KnowledgeGroup, bot_state_setup.KnowledgeQuestioningState))
	return append([]string{"🤖: KnowledgeKing is started!"}, b.askCurrentQuestion()...)
}

func (b *Bot) enterThanksForJoining() []string {
	b.transition(b.setup.State(bot_state_setup.KnowledgeGroup, bot_state_setup.KnowledgeThanksForJoiningState))

	announcement := b.stateData.Knowledge.WinnerAnnouncement()
	if b.platform.Broadcast().ActiveSpeaker() == "" {
		return []string{
			"🤖 go broadcasting...",
			fmt.Sprintf("🤖 speaking: %s", announcement),
			"🤖 stop broadcasting...",
		}
	}

	return []string{fmt.Sprintf("🤖: %s", announcement)}
}

func (b *Bot) askCurrentQuestion() []string {
	q := b.stateData.Knowledge.CurrentQuestion()
	return []string{fmt.Sprintf("🤖: %d. %s", b.stateData.Knowledge.QuestionIndex, q.Prompt)}
}

func (b *Bot) nextDefaultReply() string {
	return b.stateData.Normal.NextDefaultReply()
}

func (b *Bot) nextInteractingReply() string {
	return b.stateData.Normal.NextInteractingReply()
}

func (b *Bot) refreshNormalMode() {
	b.machine.Dispatch(bot_state_setup.PresenceChanged)
}

func (b *Bot) currentHandler() stateHandler {
	handler, ok := b.handlers[b.machine.Current()]
	if ok {
		return handler
	}
	return baseHandler{}
}

func (b *Bot) resetToNormal() {
	b.stateData.Record.ResetAll()
	b.stateData.Knowledge.ResetQuestioning()
	if b.onlineCount() >= 10 {
		b.transition(b.setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalInteractingState))
		return
	}
	b.transition(b.setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalDefaultConversationState))
}

func (b *Bot) consumeQuota(cost int) bool {
	if b.quota < cost {
		return false
	}
	b.quota -= cost
	return true
}

func (b *Bot) recordReplay() string {
	return b.stateData.Record.Replay()
}

func (b *Bot) isCorrectAnswer(content string) bool {
	return b.stateData.Knowledge.IsCorrectAnswer(content)
}

func (b *Bot) OnlineCount() int {
	return b.onlineCount()
}

func (b *Bot) BroadcastActive() bool {
	return b.platform.Broadcast().ActiveSpeaker() != ""
}

func (b *Bot) onlineCount() int {
	return b.platform.LoggedInCount() + 1
}

func (b *Bot) onlineMentions() []string {
	mentions := []string{}
	for _, member := range b.platform.MembersInLoginOrder() {
		if member.IsLoggedIn() {
			mentions = append(mentions, "@"+member.ID())
		}
	}
	return mentions
}

func (b *Bot) platformMemberIsAdmin(userID string) bool {
	member, ok := b.platform.Member(userID)
	return ok && member.IsAdmin()
}

func (b *Bot) transition(target *bot_state_setup.State) {
	b.machine.TransitionTo(target)
}

func (b *Bot) isIn(target *bot_state_setup.State) bool {
	return b.machine.IsIn(target)
}

func containsBot(tags []string) bool {
	for _, tag := range tags {
		if tag == BotID {
			return true
		}
	}
	return false
}

func toSeconds(amount int, unit string) int {
	switch unit {
	case "seconds", "second":
		return amount
	case "minutes", "minute":
		return amount * 60
	case "hours", "hour":
		return amount * 3600
	default:
		return 0
	}
}
