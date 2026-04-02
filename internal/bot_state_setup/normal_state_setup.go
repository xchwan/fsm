package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/fsm"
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

func (s *normalStateSetup) Register(b *fsm.Facade, ctx guard.GuardContext) {
	root := b.NewState(nil, nil)
	s.setRoot(root)
	s.set(NormalDefaultConversationState, b.NewState(root, s.actions.ResetDefaultReplyIndex))
	s.set(NormalInteractingState, b.NewState(root, s.actions.ResetInteractingReply))

	b.AddTransition(s.State(NormalDefaultConversationState), fsm.EventType(PresenceChanged), s.State(NormalInteractingState), func() bool {
		return guard.OnlineAtLeastTen{}.Allow(ctx)
	})
	b.AddTransition(s.State(NormalInteractingState), fsm.EventType(PresenceChanged), s.State(NormalDefaultConversationState), func() bool {
		return guard.OnlineBelowTen{}.Allow(ctx)
	})
}
