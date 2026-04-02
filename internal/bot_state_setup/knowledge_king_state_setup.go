package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

type KnowledgeKingEnterActions struct {
	ResetQuestioning      func()
	ResetThanksForJoining func()
}

type knowledgeKingStateSetup struct {
	baseStateGroup
	actions KnowledgeKingEnterActions
}

func NewKnowledgeKingStateSetup(actions KnowledgeKingEnterActions) *knowledgeKingStateSetup {
	return &knowledgeKingStateSetup{
		actions:        actions,
		baseStateGroup: newBaseStateGroup(),
	}
}

func (s *knowledgeKingStateSetup) Name() string {
	return KnowledgeKingGroup
}

func (s *knowledgeKingStateSetup) Initial() *State {
	return s.State(KnowledgeKingQuestioningState)
}

// Register has no transitions; knowledge state changes are driven by explicit TransitionTo calls.
func (s *knowledgeKingStateSetup) Register(b *fsm.Facade, _ guard.GuardContext) {
	root := b.NewState(nil, nil)
	s.setRoot(root)
	s.set(KnowledgeKingQuestioningState, b.NewState(root, s.actions.ResetQuestioning))
	s.set(KnowledgeKingThanksForJoiningState, b.NewState(root, s.actions.ResetThanksForJoining))
}
