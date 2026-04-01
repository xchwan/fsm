package bot

type stateHandler interface {
	OnLogin(b *Bot, userID string) []string
	OnLogout(b *Bot, userID string) []string
	OnMessage(b *Bot, authorID, content string, tags []string) []string
	OnPost(b *Bot, id, authorID, title, content string, tags []string) []string
	OnGoBroadcasting(b *Bot, speakerID string) []string
	OnSpeak(b *Bot, speakerID, content string) []string
	OnStopBroadcasting(b *Bot, speakerID string) []string
	OnElapsed(b *Bot, amount int, unit string) []string
}

type baseHandler struct{}

func (h baseHandler) OnLogin(_ *Bot, _ string) []string {
	return nil
}

func (h baseHandler) OnLogout(_ *Bot, _ string) []string {
	return nil
}

func (h baseHandler) OnMessage(_ *Bot, authorID, content string, tags []string) []string {
	return []string{formatChat(authorID, content, tags)}
}

func (h baseHandler) OnPost(_ *Bot, _ string, authorID, title, content string, tags []string) []string {
	return []string{formatPost(authorID, title, content, tags)}
}

func (h baseHandler) OnGoBroadcasting(_ *Bot, speakerID string) []string {
	return []string{formatBroadcastStart(speakerID)}
}

func (h baseHandler) OnSpeak(_ *Bot, speakerID, content string) []string {
	return []string{formatSpeak(speakerID, content)}
}

func (h baseHandler) OnStopBroadcasting(_ *Bot, speakerID string) []string {
	return []string{formatBroadcastStop(speakerID)}
}

func (h baseHandler) OnElapsed(_ *Bot, amount int, unit string) []string {
	return []string{formatElapsed(amount, unit)}
}
