package event

type Speak struct {
	SpeakerID string `json:"speakerId"`
	Content   string `json:"content"`
}

func (e Speak) Name() string {
	return "speak"
}
