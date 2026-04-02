package knowledge_king

import (
	"github.com/xchwan/fsm/internal/bot_data"
	"github.com/xchwan/fsm/internal/bot_state"
	"github.com/xchwan/fsm/internal/bot_state_setup"
)

type knowledgeHandler struct {
	bot_state.BaseHandler
	data *bot_data.KnowledgeData
}

func Register(setup *bot_state_setup.Setup, handlers map[*bot_state_setup.State]bot_state.StateHandler, data *bot_data.KnowledgeData) {
	handlers[setup.State(bot_state_setup.KnowledgeGroup, bot_state_setup.KnowledgeQuestioningState)] = questioningHandler{knowledgeHandler{data: data}}
	handlers[setup.State(bot_state_setup.KnowledgeGroup, bot_state_setup.KnowledgeThanksForJoiningState)] = thanksForJoiningHandler{knowledgeHandler{data: data}}
}

func toSeconds(amount int, unit string) int {
	switch unit {
	case "seconds", "second":
		return amount
	case "minutes", "minute":
		return amount * 60
	case "hours", "hour":
		return amount * 3600
	default:
		return 0
	}
}
