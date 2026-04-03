package record

import (
	"github.com/xchwan/fsm/internal/bot/bot_data"
	"github.com/xchwan/fsm/internal/bot/bot_state"
	"github.com/xchwan/fsm/internal/bot/bot_state_setup"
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

func Register(setup *bot_state_setup.Setup, data *bot_data.RecordData) {
	setup.Bind(setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordWaitingState), recordWaitingState{recordState{data: data}})
	setup.Bind(setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordRecordingState), recordingState{recordState{data: data}})
}
