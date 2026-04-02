package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

type RecordEnterActions struct {
	ResetBuffer func()
}

type recordStateSetup struct {
	baseStateGroup
	actions RecordEnterActions
}

func NewRecordStateSetup(actions RecordEnterActions) *recordStateSetup {
	return &recordStateSetup{
		actions:        actions,
		baseStateGroup: newBaseStateGroup(),
	}
}

func (s *recordStateSetup) Name() string {
	return RecordGroup
}

func (s *recordStateSetup) Initial() *State {
	return s.State(RecordWaitingState)
}

func (s *recordStateSetup) Register(b *fsm.Facade, ctx guard.GuardContext) {
	root := b.NewState(nil, nil)
	s.setRoot(root)
	s.set(RecordWaitingState, b.NewState(root, s.actions.ResetBuffer))
	s.set(RecordRecordingState, b.NewState(root, s.actions.ResetBuffer))

	b.AddTransition(s.State(RecordWaitingState), fsm.EventType(BroadcastStarted), s.State(RecordRecordingState), func() bool {
		return guard.BroadcastActive{}.Allow(ctx)
	})
	b.AddTransition(s.State(RecordRecordingState), fsm.EventType(BroadcastStopped), s.State(RecordWaitingState), nil)
}
