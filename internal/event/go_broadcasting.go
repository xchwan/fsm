package event

type GoBroadcasting struct {
	SpeakerID string `json:"speakerId"`
}

func (e GoBroadcasting) Name() string {
	return "go broadcasting"
}
