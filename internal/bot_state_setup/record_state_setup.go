package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

func registerRecordStates(r *Registry, hooks Hooks, ctx guard.Context) {
	r.AddState(Record, "", nil)
	r.AddState(RecordWaiting, Record, hooks.ResetRecordBuffer)
	r.AddState(Recording, Record, hooks.ResetRecordBuffer)
	r.AddTransition(RecordWaiting, fsm.EventType(BroadcastStarted), Recording, func() bool {
		return guard.BroadcastActive{}.Allow(ctx)
	})
	r.AddTransition(Recording, fsm.EventType(BroadcastStopped), RecordWaiting, func() bool {
		return guard.Always{}.Allow(ctx)
	})
}
