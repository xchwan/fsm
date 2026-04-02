package bot

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state_setup"
)

type recordWaitingHandler struct{ baseHandler }
type recordingHandler struct{ baseHandler }

func registerRecordHandlers(setup *bot_state_setup.Setup, handlers map[*bot_state_setup.State]stateHandler) {
	handlers[setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordWaitingState)] = recordWaitingHandler{}
	handlers[setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordRecordingState)] = recordingHandler{}
}

func (h recordWaitingHandler) OnLogout(b *Bot, userID string) []string {
	if userID == b.stateData.Record.RecorderID {
		b.resetToNormal()
	}
	return nil
}

func (h recordWaitingHandler) OnMessage(b *Bot, authorID, content string, tags []string) []string {
	lines := []string{bot_data.FormatChat(authorID, content, tags)}
	if !containsBot(tags) || content != "stop-recording" || authorID != b.stateData.Record.RecorderID {
		return lines
	}
	b.resetToNormal()
	return lines
}

func (h recordWaitingHandler) OnGoBroadcasting(b *Bot, speakerID string) []string {
	b.machine.Dispatch(bot_state_setup.BroadcastStarted)
	return []string{bot_data.FormatBroadcastStart(speakerID)}
}

func (h recordingHandler) OnLogout(b *Bot, userID string) []string {
	if userID == b.stateData.Record.RecorderID {
		b.resetToNormal()
	}
	return nil
}

func (h recordingHandler) OnMessage(b *Bot, authorID, content string, tags []string) []string {
	lines := []string{bot_data.FormatChat(authorID, content, tags)}
	if !containsBot(tags) || content != "stop-recording" || authorID != b.stateData.Record.RecorderID {
		return lines
	}
	if replay := b.recordReplay(); replay != "" {
		lines = append(lines, fmt.Sprintf("🤖: [Record Replay] %s @%s", replay, b.stateData.Record.RecorderID))
	}
	b.resetToNormal()
	return lines
}

func (h recordingHandler) OnSpeak(b *Bot, speakerID, content string) []string {
	b.stateData.Record.Buffer = append(b.stateData.Record.Buffer, content)
	return []string{bot_data.FormatSpeak(speakerID, content)}
}

func (h recordingHandler) OnStopBroadcasting(b *Bot, speakerID string) []string {
	lines := []string{bot_data.FormatBroadcastStop(speakerID)}
	if replay := b.recordReplay(); replay != "" {
		lines = append(lines, fmt.Sprintf("🤖: [Record Replay] %s @%s", replay, b.stateData.Record.RecorderID))
	}
	b.machine.Dispatch(bot_state_setup.BroadcastStopped)
	return lines
}
