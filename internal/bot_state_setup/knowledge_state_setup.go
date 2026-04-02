package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

type KnowledgeEnterActions struct {
	ResetQuestioning      func()
	ResetThanksForJoining func()
}

type knowledgeStateSetup struct {
	baseStateGroup
	actions KnowledgeEnterActions
}

func NewKnowledgeStateSetup(actions KnowledgeEnterActions) *knowledgeStateSetup {
	return &knowledgeStateSetup{
		actions:        actions,
		baseStateGroup: newBaseStateGroup(),
	}
}

func (s *knowledgeStateSetup) Name() string {
	return KnowledgeGroup
}

func (s *knowledgeStateSetup) Initial() *State {
	return s.State(KnowledgeQuestioningState)
}

// Register has no transitions; knowledge state changes are driven by explicit TransitionTo calls.
func (s *knowledgeStateSetup) Register(b *fsm.Facade, _ guard.GuardContext) {
	root := b.NewState(nil, nil)
	s.setRoot(root)
	s.set(KnowledgeQuestioningState, b.NewState(root, s.actions.ResetQuestioning))
	s.set(KnowledgeThanksForJoiningState, b.NewState(root, s.actions.ResetThanksForJoining))
}
