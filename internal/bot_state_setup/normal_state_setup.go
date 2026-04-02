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
}

func newNormalStateSetup(actions NormalEnterActions) *normalStateSetup {
	root := fsm.NewStateNode(nil, nil)
	group := newBaseStateGroup(root)
	group.set(NormalDefaultConversationState, fsm.NewStateNode(root, actions.ResetDefaultReplyIndex))
	group.set(NormalInteractingState, fsm.NewStateNode(root, actions.ResetInteractingReply))
	return &normalStateSetup{baseStateGroup: group}
}

func (s *normalStateSetup) Name() string {
	return NormalGroup
}

func (s *normalStateSetup) Initial() *State {
	return s.State(NormalDefaultConversationState)
}

func (s *normalStateSetup) Register(r *Registry, ctx guard.Context) {
	r.AddTransition(s.State(NormalDefaultConversationState), fsm.EventType(PresenceChanged), s.State(NormalInteractingState), func() bool {
		return guard.OnlineAtLeastTen{}.Allow(ctx)
	})
	r.AddTransition(s.State(NormalInteractingState), fsm.EventType(PresenceChanged), s.State(NormalDefaultConversationState), func() bool {
		return guard.OnlineBelowTen{}.Allow(ctx)
	})
}
