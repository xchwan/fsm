package normal

import (
	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state"
	"github.com/xchwan/fsm/internal/bot_state_setup"
)

type normalState struct {
	bot_state.BaseState
	data *bot_data.NormalData
}

func (h normalState) OnLogin(b bot_state.BotContext, _ string) []string {
	b.RefreshNormalMode()
	return nil
}

func (h normalState) OnLogout(b bot_state.BotContext, _ string) []string {
	b.RefreshNormalMode()
	return nil
}

func Register(setup *bot_state_setup.Setup, handlers map[*bot_state_setup.State]bot_state.BotState, data *bot_data.NormalData) {
	handlers[setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalDefaultConversationState)] = defaultConversationState{normalState{data: data}}
	handlers[setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalInteractingState)] = interactingState{normalState{data: data}}
}
