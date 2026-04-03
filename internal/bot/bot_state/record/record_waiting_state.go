package record

import (
	"github.com/xchwan/fsm/internal/bot/bot_data"
	"github.com/xchwan/fsm/internal/bot/bot_state"
	"github.com/xchwan/fsm/internal/bot/bot_state_setup"
)

type recordWaitingState struct{ recordState }

func (h recordWaitingState) OnMessage(b bot_state.BotContext, authorID, content string, tags []string) []string {
	lines := []string{bot_data.FormatChat(authorID, content, tags)}
	if !bot_state.ContainsBot(tags) || content != "stop-recording" || authorID != h.data.RecorderID {
		return lines
	}
	b.ResetToNormal()
	return lines
}

func (h recordWaitingState) OnGoBroadcasting(b bot_state.BotContext, speakerID string) []string {
	b.Dispatch(bot_state_setup.BroadcastStarted)
	return []string{bot_data.FormatBroadcastStart(speakerID)}
}
