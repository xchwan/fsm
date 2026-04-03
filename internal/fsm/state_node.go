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

