package normal

import (
	"github.com/xchwan/fsm/internal/bot/bot_data"
	"github.com/xchwan/fsm/internal/bot/bot_state"
	"github.com/xchwan/fsm/internal/bot/bot_state_setup"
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

func Register(setup *bot_state_setup.Setup, data *bot_data.NormalData) {
	setup.Bind(setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalDefaultConversationState), defaultConversationState{normalState{data: data}})
	setup.Bind(setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalInteractingState), interactingState{normalState{data: data}})
}
