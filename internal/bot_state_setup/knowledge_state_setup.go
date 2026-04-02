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
}

func NewKnowledgeStateSetup(actions KnowledgeEnterActions) *knowledgeStateSetup {
	root := fsm.NewStateNode(nil, nil)
	group := newBaseStateGroup(root)
	group.set(KnowledgeQuestioningState, fsm.NewStateNode(root, actions.ResetQuestioning))
	group.set(KnowledgeThanksForJoiningState, fsm.NewStateNode(root, actions.ResetThanksForJoining))
	return &knowledgeStateSetup{baseStateGroup: group}
}

func (s *knowledgeStateSetup) Name() string {
	return KnowledgeGroup
}

func (s *knowledgeStateSetup) Initial() *State {
	return s.State(KnowledgeQuestioningState)
}

// Register has no transitions; knowledge state changes are driven by explicit TransitionTo calls.
func (knowledgeStateSetup) Register(_ *Registry, _ guard.Context) {}
