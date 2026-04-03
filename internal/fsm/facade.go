package fsm

type Facade struct {
	transitions []Transition
	machine     *StateMachine
	initial     State
	started     bool
}

type staticEvent EventType

func (e staticEvent) Type() EventType {
	return EventType(e)
}

func NewFacade(initial State, transitions ...Transition) *Facade {
	return &Facade{
		machine: NewStateMachine(transitions, initial),
		initial: initial,
	}
}

func NewConfiguredFacade(configure func(*Facade) State) *Facade {
	f := &Facade{}
	if configure != nil {
		f.initial = configure(f)
	}
	f.machine = NewStateMachine(f.transitions, f.initial)
	f.transitions = nil
	return f
}

func (f *Facade) NewState(parent State, onEnter func()) *StateNode {
	return NewStateNode(parent, onEnter)
}

func (f *Facade) AddTransition(from State, event EventType, to State, guard func() bool) {
	f.transitions = append(f.transitions, Transition{
		From:  from,
		Event: event,
		To:    to,
		Guard: func(_ any) bool {
			if guard == nil {
				return true
			}
			return guard()
		},
	})
}

func (f *Facade) Start(ctx any) {
	if f.started {
		return
	}

	for _, state := range f.machine.active {
		state.Enter(ctx)
	}

	f.started = true
}

func (f *Facade) Dispatch(ctx any, event Event) {
	f.Start(ctx)
	f.machine.Dispatch(ctx, event)
}

func (f *Facade) DispatchType(ctx any, eventType EventType) {
	f.Dispatch(ctx, staticEvent(eventType))
}

func (f *Facade) TransitionTo(ctx any, target State) {
	f.Start(ctx)
	f.machine.transition(ctx, target)
}

func (f *Facade) Current() State {
	if len(f.machine.active) == 0 {
		return nil
	}

	return f.machine.active[len(f.machine.active)-1]
}

func (f *Facade) ActiveStates() []State {
	active := make([]State, len(f.machine.active))
	copy(active, f.machine.active)
	return active
}

func (f *Facade) IsIn(target State) bool {
	for _, state := range f.machine.active {
		if state == target {
			return true
		}
	}

	return false
}

func (f *Facade) Reset(ctx any) {
	for i := len(f.machine.active) - 1; i >= 0; i-- {
		f.machine.active[i].Exit(ctx)
	}

	f.machine.active = buildPath(f.initial)
	f.started = false
	f.Start(ctx)
}
