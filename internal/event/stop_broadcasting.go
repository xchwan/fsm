package event

type StopBroadcasting struct {
	SpeakerID string `json:"speakerId"`
}

func (e StopBroadcasting) Name() string {
	return "stop broadcasting"
}
