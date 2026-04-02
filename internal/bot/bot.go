package bot

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state"
	"github.com/xchwan/fsm/internal/bot_state/knowledge_king"
	"github.com/xchwan/fsm/internal/bot_state/normal"
	"github.com/xchwan/fsm/internal/bot_state/record"
	"github.com/xchwan/fsm/internal/bot_state_setup"
	"github.com/xchwan/fsm/internal/platform"
)

const BotID = "bot"

type Bot struct {
	platform  *platform.Platform
	setup     *bot_state_setup.Setup
	handlers  map[*bot_state_setup.State]bot_state.BotState
	stateData *bot_data.Data
	quota     int
}

func New(platform *platform.Platform, quota int) *Bot {
	b := &Bot{
		platform:  platform,
		handlers:  make(map[*bot_state_setup.State]bot_state.BotState),
		stateData: bot_data.NewData(),
		quota:     quota,
	}

	b.setup = bot_state_setup.Build(b,
		bot_state_setup.NewNormalStateSetup(bot_state_setup.NormalEnterActions{
			ResetDefaultReplyIndex: func() {
				b.stateData.Normal.ResetDefaultReplyIndex()
			},
			ResetInteractingReply: func() {
				b.stateData.Normal.ResetInteractingReply()
			},
		}),
		bot_state_setup.NewRecordStateSetup(bot_state_setup.RecordEnterActions{
			ResetBuffer: func() {
				b.stateData.Record.Reset()
			},
		}),
		bot_state_setup.NewKnowledgeKingStateSetup(bot_state_setup.KnowledgeKingEnterActions{
			ResetQuestioning: func() {
				b.stateData.KnowledgeKing.ResetQuestioning()
			},
			ResetThanksForJoining: func() {
				b.stateData.KnowledgeKing.ResetThanksForJoining()
			},
		}),
	)
	normal.Register(b.setup, b.handlers, &b.stateData.Normal)
	record.Register(b.setup, b.handlers, &b.stateData.Record)
	knowledge_king.Register(b.setup, b.handlers, &b.stateData.KnowledgeKing)

	b.setup.Start()
	b.RefreshNormalMode()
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

func (b *Bot) currentHandler() bot_state.BotState {
	handler, ok := b.handlers[b.setup.Current()]
	if ok {
		return handler
	}
	return bot_state.BaseState{}
}

// BotContext implementation

func (b *Bot) PlatformMemberIsAdmin(userID string) bool {
	member, ok := b.platform.Member(userID)
	return ok && member.IsAdmin()
}

func (b *Bot) ConsumeQuota(cost int) bool {
	if b.quota < cost {
		return false
	}
	b.quota -= cost
	return true
}

func (b *Bot) BroadcastActive() bool {
	return b.platform.Broadcast().ActiveSpeaker() != ""
}

func (b *Bot) OnlineMentions() []string {
	mentions := []string{}
	for _, member := range b.platform.MembersInLoginOrder() {
		if member.IsLoggedIn() {
			mentions = append(mentions, "@"+member.ID())
		}
	}
	return mentions
}

func (b *Bot) Transition(target *bot_state_setup.State) {
	b.setup.TransitionTo(target)
}

func (b *Bot) State(group string, path ...string) *bot_state_setup.State {
	return b.setup.State(group, path...)
}

func (b *Bot) Dispatch(eventType bot_state_setup.EventType) {
	b.setup.Dispatch(eventType)
}

func (b *Bot) RefreshNormalMode() {
	b.setup.Dispatch(bot_state_setup.PresenceChanged)
}

func (b *Bot) ResetToNormal() {
	b.stateData.Record.ResetAll()
	b.stateData.KnowledgeKing.ResetQuestioning()
	if b.OnlineCount() >= 10 {
		b.Transition(b.setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalInteractingState))
		return
	}
	b.Transition(b.setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalDefaultConversationState))
}

func (b *Bot) EnterKnowledgeKing() []string {
	b.Transition(b.setup.State(bot_state_setup.KnowledgeKingGroup, bot_state_setup.KnowledgeKingQuestioningState))
	q := b.stateData.KnowledgeKing.CurrentQuestion()
	return []string{
		"🤖: KnowledgeKing is started!",
		fmt.Sprintf("🤖: %d. %s", b.stateData.KnowledgeKing.QuestionIndex, q.Prompt),
	}
}

func (b *Bot) StartRecording(authorID string) {
	b.stateData.Record.RecorderID = authorID
	if b.BroadcastActive() {
		b.Transition(b.setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordRecordingState))
	} else {
		b.Transition(b.setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordWaitingState))
	}
}

func (b *Bot) OnlineCount() int {
	return b.platform.LoggedInCount() + 1
}
