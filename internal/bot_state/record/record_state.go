package record

import (
	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state"
	"github.com/xchwan/fsm/internal/bot_state_setup"
)

type recordHandler struct {
	bot_state.BaseHandler
	data *bot_data.RecordData
}

func (h recordHandler) OnLogout(b bot_state.BotContext, userID string) []string {
	if userID == h.data.RecorderID {
		b.ResetToNormal()
	}
	return nil
}

func Register(setup *bot_state_setup.Setup, handlers map[*bot_state_setup.State]bot_state.StateHandler, data *bot_data.RecordData) {
	handlers[setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordWaitingState)] = recordWaitingHandler{recordHandler{data: data}}
	handlers[setup.State(bot_state_setup.RecordGroup, bot_state_setup.RecordRecordingState)] = recordingHandler{recordHandler{data: data}}
}
