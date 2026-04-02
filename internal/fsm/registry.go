package fsm

type Node[ID comparable] struct {
	ID      ID
	parent  State
	onEnter func()
}

func (s *Node[ID]) Parent() State {
	return s.parent
}

func (s *Node[ID]) Enter(_ any) {
	if s.onEnter != nil {
		s.onEnter()
	}
}

func (s *Node[ID]) Exit(_ any) {}

type Registry[ID comparable] struct {
	states      map[ID]*Node[ID]
	transitions []Transition
}

func NewRegistry[ID comparable]() *Registry[ID] {
	return &Registry[ID]{
		states: make(map[ID]*Node[ID]),
	}
}

func (r *Registry[ID]) AddState(id ID, parent ID, onEnter func()) {
	var parentState State
	if parent != *new(ID) {
		parentState = r.states[parent]
	}

	r.states[id] = &Node[ID]{
		ID:      id,
		parent:  parentState,
		onEnter: onEnter,
	}
}

func (r *Registry[ID]) AddTransition(from ID, event EventType, to ID, guard func() bool) {
	r.transitions = append(r.transitions, Transition{
		From:  r.State(from),
		Event: event,
		To:    r.State(to),
		Guard: func(_ any) bool {
			if guard == nil {
				return true
			}
			return guard()
		},
	})
}

func (r *Registry[ID]) State(id ID) *Node[ID] {
	return r.states[id]
}

func (r *Registry[ID]) Transitions() []Transition {
	return append([]Transition(nil), r.transitions...)
}
