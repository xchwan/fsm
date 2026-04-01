package bot

import (
	"fmt"
	"strings"

	"github.com/waterball/fsm/internal/platform"
)

const BotID = "bot"

type NormalMode string
type RecordMode string
type KnowledgeMode string
type RootMode string

const (
	RootNormal        RootMode = "normal"
	RootRecord        RootMode = "record"
	RootKnowledgeKing RootMode = "knowledge-king"

	NormalDefault     NormalMode = "default"
	NormalInteracting NormalMode = "interacting"

	RecordWaiting   RecordMode = "waiting"
	RecordRecording RecordMode = "recording"

	KnowledgeQuestioning      KnowledgeMode = "questioning"
	KnowledgeThanksForJoining KnowledgeMode = "thanks-for-joining"
)

type Question struct {
	Prompt string
	Answer string
}

type Bot struct {
	platform *platform.Platform
	quota    int

	rootMode      RootMode
	normalMode    NormalMode
	recordMode    RecordMode
	knowledgeMode KnowledgeMode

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
		quota:              quota,
		rootMode:           RootNormal,
		normalMode:         NormalDefault,
		recordMode:         RecordWaiting,
		knowledgeMode:      KnowledgeQuestioning,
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
	b.refreshNormalMode()
	return b
}

func (b *Bot) SetQuota(quota int) {
	b.quota = quota
}

func (b *Bot) OnLogin(userID string) []string {
	_ = userID
	if b.rootMode == RootNormal {
		b.refreshNormalMode()
	}
	return nil
}

func (b *Bot) OnLogout(userID string) []string {
	if b.rootMode == RootNormal {
		b.refreshNormalMode()
	}
	if b.rootMode == RootRecord && userID == b.recorderID {
		b.resetToNormal()
	}
	return nil
}

func (b *Bot) OnMessage(authorID, content string, tags []string) []string {
	lines := []string{formatChat(authorID, content, tags)}

	switch b.rootMode {
	case RootNormal:
		lines = append(lines, b.handleNormalMessage(authorID, content, tags)...)
	case RootRecord:
		lines = append(lines, b.handleRecordMessage(authorID, content, tags)...)
	case RootKnowledgeKing:
		lines = append(lines, b.handleKnowledgeMessage(authorID, content, tags)...)
	}

	return lines
}

func (b *Bot) OnPost(id, authorID, title, content string, tags []string) []string {
	lines := []string{formatPost(authorID, title, content, tags)}

	switch {
	case b.rootMode != RootNormal:
		return lines
	case b.normalMode == NormalDefault:
		lines = append(lines, fmt.Sprintf("🤖 comment in post %s: Nice post @%s", id, authorID))
	default:
		mentions := append([]string{"@bot"}, b.onlineMentions()...)
		lines = append(lines, fmt.Sprintf("🤖 comment in post %s: How do you guys think about it? %s", id, strings.Join(mentions, ", ")))
	}

	return lines
}

func (b *Bot) OnGoBroadcasting(speakerID string) []string {
	lines := []string{fmt.Sprintf("📢 %s is broadcasting...", speakerID)}

	if b.rootMode == RootRecord {
		b.recordMode = RecordRecording
		b.recordBuffer = nil
	}

	return lines
}

func (b *Bot) OnSpeak(speakerID, content string) []string {
	lines := []string{fmt.Sprintf("📢 %s: %s", speakerID, content)}

	if b.rootMode == RootRecord && b.recordMode == RecordRecording {
		b.recordBuffer = append(b.recordBuffer, content)
	}

	return lines
}

func (b *Bot) OnStopBroadcasting(speakerID string) []string {
	lines := []string{fmt.Sprintf("📢 %s stop broadcasting", speakerID)}

	if b.rootMode == RootRecord && b.recordMode == RecordRecording {
		if replay := b.recordReplay(); replay != "" {
			lines = append(lines, fmt.Sprintf("🤖: [Record Replay] %s @%s", replay, b.recorderID))
		}
		b.recordMode = RecordWaiting
		b.recordBuffer = nil
	}

	return lines
}

func (b *Bot) OnElapsed(amount int, unit string) []string {
	lines := []string{fmt.Sprintf("🕑 %d %s elapsed...", amount, unit)}
	b.elapsedSecs += toSeconds(amount, unit)

	if b.rootMode == RootKnowledgeKing && b.knowledgeMode == KnowledgeThanksForJoining && b.elapsedSecs >= 20 {
		b.resetToNormal()
		return lines
	}
	if b.rootMode == RootKnowledgeKing && b.knowledgeMode == KnowledgeQuestioning && b.elapsedSecs >= 3600 {
		lines = append(lines, b.enterThanksForJoining()...)
		return lines
	}

	return lines
}

func (b *Bot) handleNormalMessage(authorID, content string, tags []string) []string {
	reply := b.nextNormalReply()
	lines := []string{fmt.Sprintf("🤖: %s @%s", reply, authorID)}

	if !containsBot(tags) {
		return lines
	}

	switch {
	case content == "king" && b.platformMemberIsAdmin(authorID) && b.consumeQuota(5):
		lines = append(lines, b.enterKnowledgeKing()...)
	case content == "record" && b.consumeQuota(3):
		b.rootMode = RootRecord
		b.recordMode = RecordWaiting
		b.recorderID = authorID
		if b.platform.Broadcast().ActiveSpeaker() != "" {
			b.recordMode = RecordRecording
			b.recordBuffer = nil
		}
	}

	return lines
}

func (b *Bot) handleRecordMessage(authorID, content string, tags []string) []string {
	if !containsBot(tags) || content != "stop-recording" || authorID != b.recorderID {
		return nil
	}

	var lines []string
	if replay := b.recordReplay(); replay != "" {
		lines = append(lines, fmt.Sprintf("🤖: [Record Replay] %s @%s", replay, b.recorderID))
	}
	b.resetToNormal()
	return lines
}

func (b *Bot) handleKnowledgeMessage(authorID, content string, tags []string) []string {
	if containsBot(tags) && content == "king-stop" && b.platformMemberIsAdmin(authorID) {
		b.resetToNormal()
		return nil
	}

	if b.knowledgeMode == KnowledgeThanksForJoining {
		if containsBot(tags) && content == "play again" && b.consumeQuota(5) {
			lines := []string{"🤖: KnowledgeKing is gonna start again!"}
			b.questionIndex = 0
			b.scores = make(map[string]int)
			b.knowledgeMode = KnowledgeQuestioning
			b.elapsedSecs = 0
			lines = append(lines, b.askCurrentQuestion()...)
			return lines
		}
		return nil
	}

	if !containsBot(tags) || !b.isCorrectAnswer(content) {
		return nil
	}

	b.scores[authorID]++
	lines := []string{fmt.Sprintf("🤖: Congrats! you got the answer! @%s", authorID)}
	b.questionIndex++
	if b.questionIndex >= len(b.questions) {
		lines = append(lines, b.enterThanksForJoining()...)
		return lines
	}

	lines = append(lines, b.askCurrentQuestion()...)
	return lines
}

func (b *Bot) enterKnowledgeKing() []string {
	b.rootMode = RootKnowledgeKing
	b.knowledgeMode = KnowledgeQuestioning
	b.questionIndex = 0
	b.scores = make(map[string]int)
	b.elapsedSecs = 0
	return append([]string{"🤖: KnowledgeKing is started!"}, b.askCurrentQuestion()...)
}

func (b *Bot) enterThanksForJoining() []string {
	b.knowledgeMode = KnowledgeThanksForJoining
	b.elapsedSecs = 0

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

func (b *Bot) nextNormalReply() string {
	if b.normalMode == NormalInteracting {
		reply := b.interactingReplies[b.interactReplyIndex%len(b.interactingReplies)]
		b.interactReplyIndex = (b.interactReplyIndex + 1) % len(b.interactingReplies)
		return reply
	}

	reply := b.defaultReplies[b.defaultReplyIndex%len(b.defaultReplies)]
	b.defaultReplyIndex = (b.defaultReplyIndex + 1) % len(b.defaultReplies)
	return reply
}

func (b *Bot) refreshNormalMode() {
	next := NormalDefault
	if b.onlineCount() >= 10 {
		next = NormalInteracting
	}
	if b.normalMode != next {
		if next == NormalDefault {
			b.defaultReplyIndex = 0
		} else {
			b.interactReplyIndex = 0
		}
	}
	b.normalMode = next
}

func (b *Bot) resetToNormal() {
	b.rootMode = RootNormal
	b.recordMode = RecordWaiting
	b.knowledgeMode = KnowledgeQuestioning
	b.recorderID = ""
	b.recordBuffer = nil
	b.questionIndex = 0
	b.scores = make(map[string]int)
	b.elapsedSecs = 0
	b.refreshNormalMode()
	if b.normalMode == NormalDefault {
		b.defaultReplyIndex = 0
	} else {
		b.interactReplyIndex = 0
	}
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

func formatChat(authorID, content string, tags []string) string {
	if len(tags) == 0 {
		return fmt.Sprintf("💬 %s: %s", authorID, content)
	}
	mentions := make([]string, 0, len(tags))
	for _, tag := range tags {
		mentions = append(mentions, "@"+tag)
	}
	return fmt.Sprintf("💬 %s: %s %s", authorID, content, strings.Join(mentions, ", "))
}

func formatPost(authorID, title, content string, tags []string) string {
	line := fmt.Sprintf("%s: 【%s】%s", authorID, title, content)
	if len(tags) == 0 {
		return line
	}
	mentions := make([]string, 0, len(tags))
	for _, tag := range tags {
		mentions = append(mentions, "@"+tag)
	}
	return line + " " + strings.Join(mentions, ", ")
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
