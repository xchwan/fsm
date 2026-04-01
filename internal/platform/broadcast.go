package platform

import "fmt"

type Speech struct {
	SpeakerID string
	Content   string
}

type Broadcast struct {
	platform      *Platform
	activeSpeaker string
	speeches      []Speech
}

func NewBroadcast(platform *Platform) *Broadcast {
	return &Broadcast{platform: platform}
}

func (b *Broadcast) GoBroadcasting(speakerID string) error {
	member, ok := b.platform.Member(speakerID)
	if !ok {
		return fmt.Errorf("member %q not found", speakerID)
	}
	if !member.IsLoggedIn() {
		return fmt.Errorf("member %q is not logged in", speakerID)
	}
	if b.activeSpeaker != "" {
		return fmt.Errorf("broadcast already started by %q", b.activeSpeaker)
	}

	b.activeSpeaker = speakerID
	return nil
}

func (b *Broadcast) StopBroadcasting(speakerID string) error {
	if b.activeSpeaker == "" {
		return fmt.Errorf("broadcast is not active")
	}
	if b.activeSpeaker != speakerID {
		return fmt.Errorf("member %q is not the active speaker", speakerID)
	}

	b.activeSpeaker = ""
	return nil
}

func (b *Broadcast) Speak(speakerID, content string) error {
	if b.activeSpeaker == "" {
		return fmt.Errorf("broadcast is not active")
	}
	if b.activeSpeaker != speakerID {
		return fmt.Errorf("member %q is not the active speaker", speakerID)
	}

	b.speeches = append(b.speeches, Speech{
		SpeakerID: speakerID,
		Content:   content,
	})
	return nil
}

func (b *Broadcast) Start(speakerID string) error {
	return b.GoBroadcasting(speakerID)
}

func (b *Broadcast) Stop(speakerID string) error {
	return b.StopBroadcasting(speakerID)
}

func (b *Broadcast) ActiveSpeaker() string {
	return b.activeSpeaker
}

func (b *Broadcast) Speeches() []Speech {
	speeches := make([]Speech, len(b.speeches))
	copy(speeches, b.speeches)
	return speeches
}
