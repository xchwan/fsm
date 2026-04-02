package bot_state_setup

import "github.com/xchwan/fsm/internal/guard"

func registerNormalStates(r *Registry, hooks Hooks) {
	r.AddState(Normal, "", nil)
	r.AddState(DefaultConversation, Normal, hooks.ResetDefaultReplyIndex)
	r.AddState(Interacting, Normal, hooks.ResetInteractingReply)
	r.AddTransition(DefaultConversation, PresenceChanged, Interacting, guard.OnlineAtLeastTen{})
	r.AddTransition(Interacting, PresenceChanged, DefaultConversation, guard.OnlineBelowTen{})
}
