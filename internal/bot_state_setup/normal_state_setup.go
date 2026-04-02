package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

func registerNormalStates(r *Registry, hooks Hooks, ctx guard.Context) {
	r.AddState(Normal, "", nil)
	r.AddState(DefaultConversation, Normal, hooks.ResetDefaultReplyIndex)
	r.AddState(Interacting, Normal, hooks.ResetInteractingReply)
	r.AddTransition(DefaultConversation, fsm.EventType(PresenceChanged), Interacting, func() bool {
		return guard.OnlineAtLeastTen{}.Allow(ctx)
	})
	r.AddTransition(Interacting, fsm.EventType(PresenceChanged), DefaultConversation, func() bool {
		return guard.OnlineBelowTen{}.Allow(ctx)
	})
}
