package knowledge_king

import (
	"github.com/xchwan/fsm/internal/bot/bot_data"
	"github.com/xchwan/fsm/internal/bot/bot_state"
	"github.com/xchwan/fsm/internal/bot/bot_state_setup"
)

type knowledgeKingState struct {
	bot_state.BaseState
	data *bot_data.KnowledgeKingData
}

func Register(setup *bot_state_setup.Setup, data *bot_data.KnowledgeKingData) {
	setup.Bind(setup.State(bot_state_setup.KnowledgeKingGroup, bot_state_setup.KnowledgeKingQuestioningState), questioningState{knowledgeKingState{data: data}})
	setup.Bind(setup.State(bot_state_setup.KnowledgeKingGroup, bot_state_setup.KnowledgeKingThanksForJoiningState), thanksForJoiningState{knowledgeKingState{data: data}})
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
