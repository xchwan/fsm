package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

type recordStateSetup struct {
	baseStateGroup
}

func newRecordStateSetup(hooks Hooks) *recordStateSetup {
	root := fsm.NewStateNode(nil, nil)
	group := newBaseStateGroup(root)
	group.set(RecordWaitingState, fsm.NewStateNode(root, hooks.ResetRecordBuffer))
	group.set(RecordRecordingState, fsm.NewStateNode(root, hooks.ResetRecordBuffer))
	return &recordStateSetup{baseStateGroup: group}
}

func (s *recordStateSetup) Name() string {
	return RecordGroup
}

func (s *recordStateSetup) Initial() *State {
	return s.State(RecordWaitingState)
}

func (s *recordStateSetup) Register(r *Registry, ctx guard.Context) {
	r.AddTransition(s.State(RecordWaitingState), fsm.EventType(BroadcastStarted), s.State(RecordRecordingState), func() bool {
		return guard.BroadcastActive{}.Allow(ctx)
	})
	r.AddTransition(s.State(RecordRecordingState), fsm.EventType(BroadcastStopped), s.State(RecordWaitingState), func() bool {
		return guard.Always{}.Allow(ctx)
	})
}
