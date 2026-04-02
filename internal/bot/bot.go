package bot

import (
	"fmt"
	"strings"

	"github.com/xchwan/fsm/internal/bot_state"
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/platform"
)

const BotID = "bot"

type Question struct {
	Prompt string
	Answer string
}

type Bot struct {
	platform *platform.Platform
	machine  *fsm.Facade
	registry *bot_state.Registry
	handlers map[bot_state.ID]stateHandler
	quota    int

	defaultReplies     []string
	interactingReplies []string
	defaultReplyIndex  int
	interactReplyIndex int

	recorderID    string
	recordBuffer  []string
	questionIndex int
	scores        map[string]int
	questions     []Question
	elapsedSecs   int
}

func New(platform *platform.Platform, quota int) *Bot {
	b := &Bot{
		platform:           platform,
		handlers:           make(map[bot_state.ID]stateHandler),
		quota:              quota,
		defaultReplies:     []string{"good to hear", "thank you", "How are you"},
		interactingReplies: []string{"Hi hi😁", "I like your idea!"},
		scores:             make(map[string]int),
		questions: []Question{
			{
				Prompt: "請問哪個 SQL 語句用於選擇所有的行？\nA) SELECT *\nB) SELECT ALL\nC) SELECT ROWS\nD) SELECT DATA",
				Answer: "A",
			},
			{
				Prompt: "請問哪個 CSS 屬性可用於設置文字的顏色？\nA) text-align\nB) font-size\nC) color\nD) padding",
				Answer: "C",
			},
			{
				Prompt: "請問在計算機科學中，「XML」代表什麼？\nA) Extensible Markup Language\nB) Extensible Modeling Language\nC) Extended Markup Language\nD) Extended Modeling Language",
				Answer: "A",
			},
		},
	}

	b.registry = bot_state.Build(b, bot_state.Hooks{
		ResetDefaultReplyIndex: func() {
			b.defaultReplyIndex = 0
		},
		ResetInteractingReply: func() {
			b.interactReplyIndex = 0
		},
		ResetRecordBuffer: func() {
			b.recordBuffer = nil
		},
		ResetQuestioning: func() {
			b.questionIndex = 0
			b.scores = make(map[string]int)
			b.elapsedSecs = 0
		},
		ResetThanksForJoining: func() {
			b.elapsedSecs = 0
		},
	})
	for _, register := range []func(map[bot_state.ID]stateHandler){
		registerNormalHandlers,
		registerRecordHandlers,
		registerKnowledgeHandlers,
	} {
		register(b.handlers)
	}
	b.machine = fsm.NewFacade(b.state(bot_state.DefaultConversation), b.registry.Transitions()...)
	b.machine.Start(nil)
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
	b.transition(bot_state.Questioning)
	return append([]string{"🤖: KnowledgeKing is started!"}, b.askCurrentQuestion()...)
}

func (b *Bot) enterThanksForJoining() []string {
	b.transition(bot_state.ThanksForJoining)

	announcement := b.winnerAnnouncement()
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
	q := b.questions[b.questionIndex]
	return []string{fmt.Sprintf("🤖: %d. %s", b.questionIndex, q.Prompt)}
}

func (b *Bot) nextDefaultReply() string {
	reply := b.defaultReplies[b.defaultReplyIndex%len(b.defaultReplies)]
	b.defaultReplyIndex = (b.defaultReplyIndex + 1) % len(b.defaultReplies)
	return reply
}

func (b *Bot) nextInteractingReply() string {
	reply := b.interactingReplies[b.interactReplyIndex%len(b.interactingReplies)]
	b.interactReplyIndex = (b.interactReplyIndex + 1) % len(b.interactingReplies)
	return reply
}

func (b *Bot) refreshNormalMode() {
	b.machine.DispatchType(nil, fsm.EventType(bot_state.PresenceChanged))
}

func (b *Bot) currentHandler() stateHandler {
	handler, ok := b.handlers[b.currentStateID()]
	if ok {
		return handler
	}
	return baseHandler{}
}

func (b *Bot) resetToNormal() {
	b.recorderID = ""
	b.recordBuffer = nil
	b.questionIndex = 0
	b.scores = make(map[string]int)
	b.elapsedSecs = 0
	if b.onlineCount() >= 10 {
		b.transition(bot_state.Interacting)
		return
	}
	b.transition(bot_state.DefaultConversation)
}

func (b *Bot) consumeQuota(cost int) bool {
	if b.quota < cost {
		return false
	}
	b.quota -= cost
	return true
}

func (b *Bot) recordReplay() string {
	return strings.Join(b.recordBuffer, "\n")
}

func (b *Bot) isCorrectAnswer(content string) bool {
	if b.questionIndex >= len(b.questions) {
		return false
	}
	return strings.TrimSpace(content) == b.questions[b.questionIndex].Answer
}

func (b *Bot) winnerAnnouncement() string {
	if len(b.scores) == 0 {
		return "Tie!"
	}

	var winner string
	best := -1
	tie := false
	for userID, score := range b.scores {
		switch {
		case score > best:
			best = score
			winner = userID
			tie = false
		case score == best:
			tie = true
		}
	}

	if tie {
		return "Tie!"
	}
	return fmt.Sprintf("The winner is %s", winner)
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

func (b *Bot) state(id bot_state.ID) *bot_state.State {
	return b.registry.State(id)
}

func (b *Bot) transition(id bot_state.ID) {
	b.machine.TransitionTo(nil, b.state(id))
}

func (b *Bot) isIn(id bot_state.ID) bool {
	return b.machine.IsIn(b.state(id))
}

func (b *Bot) currentStateID() bot_state.ID {
	current, _ := b.machine.Current().(*bot_state.State)
	if current == nil {
		return ""
	}
	return current.ID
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
