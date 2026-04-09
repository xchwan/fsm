package fsm

type StateMachine struct {
	active      []State
	transitions map[State]map[EventType][]Transition
}

func NewStateMachine(transitions []Transition, initial State) *StateMachine {
	sm := &StateMachine{
		transitions: make(map[State]map[EventType][]Transition),
	}

	for _, t := range transitions {
		if sm.transitions[t.From] == nil {
			sm.transitions[t.From] = make(map[EventType][]Transition)
		}
		sm.transitions[t.From][t.Event] = append(
			sm.transitions[t.From][t.Event],
			t,
		)
	}

	sm.active = buildPath(initial)

	return sm
}

func buildPath(s State) []State {
	var path []State

	for s != nil {
		path = append([]State{s}, path...)
		s = s.Parent()
	}

	return path
}

func (sm *StateMachine) Dispatch(ctx any, e Event) {
	for i := len(sm.active) - 1; i >= 0; i-- {
		s := sm.active[i]

		if ts, ok := sm.transitions[s][e.Type()]; ok {
			for _, t := range ts {
				if t.Guard == nil || t.Guard.Allow(ctx) {
					sm.transition(ctx, t.To)
					return
				}
			}
		}
	}
}

func (sm *StateMachine) transition(ctx any, target State) {
	fromPath := sm.active
	toPath := buildPath(target)

	lca := findLCA(fromPath, toPath)

	for i := len(fromPath) - 1; i > lca; i-- {
		fromPath[i].Exit(ctx)
	}

	for i := lca + 1; i < len(toPath); i++ {
		toPath[i].Enter(ctx)
	}

	sm.active = toPath
}

func findLCA(a, b []State) int {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	return i - 1
}
