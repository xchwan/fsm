package fsm

type State interface {
	Parent() State
	Enter(ctx any)
	Exit(ctx any)
}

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

type Builder struct {
	transitions []Transition
}

func NewBuilder() *Builder {
	return &Builder{}
}

func (b *Builder) NewState(parent State, onEnter func()) *StateNode {
	return NewStateNode(parent, onEnter)
}

func (b *Builder) AddTransition(from State, event EventType, to State, guard func() bool) {
	b.transitions = append(b.transitions, Transition{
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

func (b *Builder) Transitions() []Transition {
	return append([]Transition(nil), b.transitions...)
}
