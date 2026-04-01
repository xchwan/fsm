package bot

import "github.com/xchwan/fsm/internal/fsm"

type botState struct {
	parent  fsm.State
	onEnter func()
}

func (s *botState) Parent() fsm.State {
	return s.parent
}

func (s *botState) Enter(_ any) {
	if s.onEnter != nil {
		s.onEnter()
	}
}

func (s *botState) Exit(_ any) {}
