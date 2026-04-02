package bot_data

import (
	"fmt"
	"strings"
)

type Question struct {
	Prompt string
	Answer string
}

type NormalData struct {
	defaultReplies     []string
	interactingReplies []string
	defaultReplyIndex  int
	interactReplyIndex int
}

func newNormalData() NormalData {
	return NormalData{
		defaultReplies:     []string{"good to hear", "thank you", "How are you"},
		interactingReplies: []string{"Hi hi😁", "I like your idea!"},
	}
}

func (d *NormalData) ResetDefaultReplyIndex() {
	d.defaultReplyIndex = 0
}

func (d *NormalData) ResetInteractingReply() {
	d.interactReplyIndex = 0
}

func (d *NormalData) NextDefaultReply() string {
	reply := d.defaultReplies[d.defaultReplyIndex%len(d.defaultReplies)]
	d.defaultReplyIndex = (d.defaultReplyIndex + 1) % len(d.defaultReplies)
	return reply
}

func (d *NormalData) NextInteractingReply() string {
	reply := d.interactingReplies[d.interactReplyIndex%len(d.interactingReplies)]
	d.interactReplyIndex = (d.interactReplyIndex + 1) % len(d.interactingReplies)
	return reply
}

type RecordData struct {
	RecorderID string
	Buffer     []string
}

func (d *RecordData) Reset() {
	d.Buffer = nil
}

func (d *RecordData) ResetAll() {
	d.RecorderID = ""
	d.Buffer = nil
}

func (d *RecordData) Replay() string {
	return strings.Join(d.Buffer, "\n")
}

type KnowledgeKingData struct {
	QuestionIndex int
	Scores        map[string]int
	Questions     []Question
	ElapsedSecs   int
}

func newKnowledgeKingData() KnowledgeKingData {
	return KnowledgeKingData{
		Scores: make(map[string]int),
		Questions: []Question{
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
}

func (d *KnowledgeKingData) ResetQuestioning() {
	d.QuestionIndex = 0
	d.Scores = make(map[string]int)
	d.ElapsedSecs = 0
}

func (d *KnowledgeKingData) ResetThanksForJoining() {
	d.ElapsedSecs = 0
}

func (d *KnowledgeKingData) CurrentQuestion() Question {
	return d.Questions[d.QuestionIndex]
}

func (d *KnowledgeKingData) IsCorrectAnswer(content string) bool {
	if d.QuestionIndex >= len(d.Questions) {
		return false
	}
	return strings.TrimSpace(content) == d.Questions[d.QuestionIndex].Answer
}

func (d *KnowledgeKingData) WinnerAnnouncement() string {
	if len(d.Scores) == 0 {
		return "Tie!"
	}

	var winner string
	best := -1
	tie := false
	for userID, score := range d.Scores {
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

type Data struct {
	Normal        NormalData
	Record        RecordData
	KnowledgeKing KnowledgeKingData
}

func NewData() *Data {
	return &Data{
		Normal:        newNormalData(),
		KnowledgeKing: newKnowledgeKingData(),
	}
}
