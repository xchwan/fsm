package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/bot/bot_guard"
)

type RecordEnterActions struct {
	ResetBuffer     func()
	OnResetToNormal func()
	InitRecording   func(authorID string)
	BroadcastActive func() bool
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

func (s *recordStateSetup) Register(r *Registrar, ctx bot_guard.GuardContext) {
	root := r.NewState(nil, nil)
	s.setRoot(root)
	s.set(RecordWaitingState, r.NewState(root, s.actions.ResetBuffer))
	s.set(RecordRecordingState, r.NewState(root, s.actions.ResetBuffer))

	r.AddTransition(s.State(RecordWaitingState), BroadcastStarted, s.State(RecordRecordingState), func() bool {
		return bot_guard.BroadcastActive{}.Allow(ctx)
	})
	r.AddTransition(s.State(RecordRecordingState), BroadcastStopped, s.State(RecordWaitingState), nil)
}

func (s *recordStateSetup) CleanupForNormal() {
	if s.actions.OnResetToNormal != nil {
		s.actions.OnResetToNormal()
	}
}

func (s *recordStateSetup) StartRecording(setup *Setup, authorID string) {
	if s.actions.InitRecording != nil {
		s.actions.InitRecording(authorID)
	}
	if s.actions.BroadcastActive != nil && s.actions.BroadcastActive() {
		setup.TransitionTo(s.State(RecordRecordingState))
	} else {
		setup.TransitionTo(s.State(RecordWaitingState))
	}
}
