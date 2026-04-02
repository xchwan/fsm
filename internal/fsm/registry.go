package fsm

type StateNode struct {
	parent  State
	onEnter func()
}

func NewStateNode(parent State, onEnter func()) *StateNode {
	return &StateNode{
		parent:  parent,
		onEnter: onEnter,
	}
}

func (s *StateNode) Parent() State {
	return s.parent
}

func (s *StateNode) Enter(_ any) {
	if s.onEnter != nil {
		s.onEnter()
	}
}

func (s *StateNode) Exit(_ any) {}

type Registry struct {
	transitions []Transition
}

func NewRegistry() *Registry {
	return &Registry{}
}

func (r *Registry) AddTransition(from State, event EventType, to State, guard func() bool) {
	r.transitions = append(r.transitions, Transition{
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

func (r *Registry) Transitions() []Transition {
	return append([]Transition(nil), r.transitions...)
}
