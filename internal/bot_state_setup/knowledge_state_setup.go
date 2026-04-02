package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

type knowledgeStateSetup struct {
	baseStateGroup
}

func newKnowledgeStateSetup(hooks Hooks) *knowledgeStateSetup {
	root := fsm.NewStateNode(nil, nil)
	group := newBaseStateGroup(root)
	group.set(KnowledgeQuestioningState, fsm.NewStateNode(root, hooks.ResetQuestioning))
	group.set(KnowledgeThanksForJoiningState, fsm.NewStateNode(root, hooks.ResetThanksForJoining))
	return &knowledgeStateSetup{baseStateGroup: group}
}

func (s *knowledgeStateSetup) Name() string {
	return KnowledgeGroup
}

func (s *knowledgeStateSetup) Initial() *State {
	return s.State(KnowledgeQuestioningState)
}

func (knowledgeStateSetup) Register(_ *Registry, _ guard.Context) {}
