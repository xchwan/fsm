package bot_state_setup

import "github.com/xchwan/fsm/internal/guard"

func registerRecordStates(r *Registry, hooks Hooks) {
	r.AddState(Record, "", nil)
	r.AddState(RecordWaiting, Record, hooks.ResetRecordBuffer)
	r.AddState(Recording, Record, hooks.ResetRecordBuffer)
	r.AddTransition(RecordWaiting, BroadcastStarted, Recording, guard.BroadcastActive{})
	r.AddTransition(Recording, BroadcastStopped, RecordWaiting, guard.Always{})
}
