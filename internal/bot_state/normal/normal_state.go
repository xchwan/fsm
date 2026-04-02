package normal

import (
	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state"
	"github.com/xchwan/fsm/internal/bot_state_setup"
)

type normalHandler struct {
	bot_state.BaseHandler
	data *bot_data.NormalData
}

func (h normalHandler) OnLogin(b bot_state.BotContext, _ string) []string {
	b.RefreshNormalMode()
	return nil
}

func (h normalHandler) OnLogout(b bot_state.BotContext, _ string) []string {
	b.RefreshNormalMode()
	return nil
}

func Register(setup *bot_state_setup.Setup, handlers map[*bot_state_setup.State]bot_state.StateHandler, data *bot_data.NormalData) {
	handlers[setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalDefaultConversationState)] = defaultConversationHandler{normalHandler{data: data}}
	handlers[setup.State(bot_state_setup.NormalGroup, bot_state_setup.NormalInteractingState)] = interactingHandler{normalHandler{data: data}}
}
