package bot_state_setup

import (
	"fmt"
	"strings"

	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

type EventType string
type State = fsm.StateNode

const (
	NormalGroup        = "normal"
	RecordGroup        = "record"
	KnowledgeKingGroup = "knowledge"

	PresenceChanged  EventType = "presence-changed"
	BroadcastStarted EventType = "broadcast-started"
	BroadcastStopped EventType = "broadcast-stopped"

	NormalDefaultConversationState     = "default-conversation"
	NormalInteractingState             = "interacting"
	RecordWaitingState                 = "waiting"
	RecordRecordingState               = "recording"
	KnowledgeKingQuestioningState      = "questioning"
	KnowledgeKingThanksForJoiningState = "thanks-for-joining"
)

type Group interface {
	StateGroup
	Name() string
	Initial() *State
	Register(b *fsm.Facade, ctx guard.GuardContext)
}

type StateGroup interface {
	State(path ...string) *State
}

type baseStateGroup struct {
	root   *State
	states map[string]*State
}

func newBaseStateGroup() baseStateGroup {
	return baseStateGroup{
		states: make(map[string]*State),
	}
}

func (g *baseStateGroup) setRoot(root *State) {
	g.root = root
}

func (g *baseStateGroup) State(path ...string) *State {
	if len(path) == 0 {
		return g.root
	}
	return g.states[strings.Join(path, "/")]
}

func (g *baseStateGroup) set(path string, state *State) {
	g.states[path] = state
}

type Setup struct {
	groups []Group
	lookup map[string]StateGroup
	facade *fsm.Facade
}

func Build(ctx guard.GuardContext, initial Group, rest ...Group) *Setup {
	groups := append([]Group{initial}, rest...)
	setup := &Setup{
		groups: groups,
		lookup: make(map[string]StateGroup, len(groups)),
	}
	for _, group := range groups {
		setup.lookup[group.Name()] = group
	}
	setup.facade = fsm.NewConfiguredFacade(func(f *fsm.Facade) fsm.State {
		for _, group := range setup.groups {
			group.Register(f, ctx)
		}
		return initial.Initial()
	})
	return setup
}

func (s *Setup) Start() {
	s.facade.Start(nil)
}

func (s *Setup) Dispatch(eventType EventType) {
	s.facade.DispatchType(nil, fsm.EventType(eventType))
}

func (s *Setup) TransitionTo(target *State) {
	s.facade.TransitionTo(nil, target)
}

func (s *Setup) Current() *State {
	cur := s.facade.Current()
	if cur == nil {
		return nil
	}
	node, ok := cur.(*State)
	if !ok {
		panic(fmt.Sprintf("bot_state_setup: unexpected state type %T", cur))
	}
	return node
}

func (s *Setup) IsIn(target *State) bool {
	return s.facade.IsIn(target)
}

func (s *Setup) State(group string, path ...string) *State {
	stateGroup, ok := s.lookup[group]
	if !ok {
		panic(fmt.Sprintf("bot_state_setup: unknown group %q", group))
	}
	return stateGroup.State(path...)
}
