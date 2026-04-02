package record

import (
	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state"
	"github.com/xchwan/fsm/internal/bot_state_setup"
)

type recordState struct {
	bot_state.BaseState
	data *bot_data.RecordData
}

func (h recordState) OnLogout(b bot_state.BotContext, userID string) []string {
	if userID == h.data.RecorderID {
		b.ResetToNormal()
	}
	return nil
}

func Register(setup *bot_state_setup.Setup, handlers map[*bot_state_setup.State]bot_state.BotState, data *bot_data.RecordData) {
	handlers[setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordWaitingState)] = recordWaitingState{recordState{data: data}}
	handlers[setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordRecordingState)] = recordingState{recordState{data: data}}
}
