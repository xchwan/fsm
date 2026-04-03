package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/bot/bot_guard"
)

type KnowledgeKingEnterActions struct {
	ResetQuestioning      func()
	ResetThanksForJoining func()
	OnResetToNormal       func()
	InitialMessages       func() []string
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
func (s *knowledgeKingStateSetup) Register(r *Registrar, _ bot_guard.GuardContext) {
	root := r.NewState(nil, nil)
	s.setRoot(root)
	s.set(KnowledgeKingQuestioningState, r.NewState(root, s.actions.ResetQuestioning))
	s.set(KnowledgeKingThanksForJoiningState, r.NewState(root, s.actions.ResetThanksForJoining))
}

func (s *knowledgeKingStateSetup) CleanupForNormal() {
	if s.actions.OnResetToNormal != nil {
		s.actions.OnResetToNormal()
	}
}

func (s *knowledgeKingStateSetup) EnterKnowledgeKing() []string {
	if s.actions.InitialMessages != nil {
		return s.actions.InitialMessages()
	}
	return nil
}
