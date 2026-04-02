package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/guard"
)

type NormalEnterActions struct {
	ResetDefaultReplyIndex func()
	ResetInteractingReply  func()
}

type normalStateSetup struct {
	baseStateGroup
	actions NormalEnterActions
}

func NewNormalStateSetup(actions NormalEnterActions) *normalStateSetup {
	return &normalStateSetup{
		actions:        actions,
		baseStateGroup: newBaseStateGroup(),
	}
}

func (s *normalStateSetup) Name() string {
	return NormalGroup
}

func (s *normalStateSetup) Initial() *State {
	return s.State(NormalDefaultConversationState)
}

func (s *normalStateSetup) Register(r *Registrar, ctx guard.GuardContext) {
	root := r.NewState(nil, nil)
	s.setRoot(root)
	s.set(NormalDefaultConversationState, r.NewState(root, s.actions.ResetDefaultReplyIndex))
	s.set(NormalInteractingState, r.NewState(root, s.actions.ResetInteractingReply))

	r.AddTransition(s.State(NormalDefaultConversationState), PresenceChanged, s.State(NormalInteractingState), func() bool {
		return guard.OnlineAtLeastTen{}.Allow(ctx)
	})
	r.AddTransition(s.State(NormalInteractingState), PresenceChanged, s.State(NormalDefaultConversationState), func() bool {
		return guard.OnlineBelowTen{}.Allow(ctx)
	})
}
