package bot

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot_state"
	"github.com/xchwan/fsm/internal/fsm"
)

type recordWaitingHandler struct{ baseHandler }
type recordingHandler struct{ baseHandler }

func registerRecordHandlers(handlers map[bot_state.ID]stateHandler) {
	handlers[bot_state.RecordWaiting] = recordWaitingHandler{}
	handlers[bot_state.Recording] = recordingHandler{}
}

func (h recordWaitingHandler) OnLogout(b *Bot, userID string) []string {
	if userID == b.recorderID {
		b.resetToNormal()
	}
	return nil
}

func (h recordWaitingHandler) OnMessage(b *Bot, authorID, content string, tags []string) []string {
	lines := []string{formatChat(authorID, content, tags)}
	if !containsBot(tags) || content != "stop-recording" || authorID != b.recorderID {
		return lines
	}
	b.resetToNormal()
	return lines
}

func (h recordWaitingHandler) OnGoBroadcasting(b *Bot, speakerID string) []string {
	b.machine.DispatchType(nil, fsm.EventType(bot_state.BroadcastStarted))
	return []string{formatBroadcastStart(speakerID)}
}

func (h recordingHandler) OnLogout(b *Bot, userID string) []string {
	if userID == b.recorderID {
		b.resetToNormal()
	}
	return nil
}

func (h recordingHandler) OnMessage(b *Bot, authorID, content string, tags []string) []string {
	lines := []string{formatChat(authorID, content, tags)}
	if !containsBot(tags) || content != "stop-recording" || authorID != b.recorderID {
		return lines
	}
	if replay := b.recordReplay(); replay != "" {
		lines = append(lines, fmt.Sprintf("🤖: [Record Replay] %s @%s", replay, b.recorderID))
	}
	b.resetToNormal()
	return lines
}

func (h recordingHandler) OnSpeak(b *Bot, speakerID, content string) []string {
	b.recordBuffer = append(b.recordBuffer, content)
	return []string{formatSpeak(speakerID, content)}
}

func (h recordingHandler) OnStopBroadcasting(b *Bot, speakerID string) []string {
	lines := []string{formatBroadcastStop(speakerID)}
	if replay := b.recordReplay(); replay != "" {
		lines = append(lines, fmt.Sprintf("🤖: [Record Replay] %s @%s", replay, b.recorderID))
	}
	b.machine.DispatchType(nil, fsm.EventType(bot_state.BroadcastStopped))
	return lines
}
