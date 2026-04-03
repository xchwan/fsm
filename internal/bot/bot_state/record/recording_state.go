package record

import (
	"fmt"

	"github.com/xchwan/fsm/internal/bot/bot_data"
	"github.com/xchwan/fsm/internal/bot/bot_state"
	"github.com/xchwan/fsm/internal/bot/bot_state_setup"
)

type recordingState struct{ recordState }

func (h recordingState) OnMessage(b bot_state.BotContext, authorID, content string, tags []string) []string {
	lines := []string{bot_data.FormatChat(authorID, content, tags)}
	if !bot_state.ContainsBot(tags) || content != "stop-recording" || authorID != h.data.RecorderID {
		return lines
	}
	if replay := h.data.Replay(); replay != "" {
		lines = append(lines, fmt.Sprintf("🤖: [Record Replay] %s @%s", replay, h.data.RecorderID))
	}
	b.ResetToNormal()
	return lines
}

func (h recordingState) OnSpeak(_ bot_state.BotContext, speakerID, content string) []string {
	h.data.Buffer = append(h.data.Buffer, content)
	return []string{bot_data.FormatSpeak(speakerID, content)}
}

func (h recordingState) OnStopBroadcasting(b bot_state.BotContext, speakerID string) []string {
	lines := []string{bot_data.FormatBroadcastStop(speakerID)}
	if replay := h.data.Replay(); replay != "" {
		lines = append(lines, fmt.Sprintf("🤖: [Record Replay] %s @%s", replay, h.data.RecorderID))
	}
	b.Dispatch(bot_state_setup.BroadcastStopped)
	return lines
}
