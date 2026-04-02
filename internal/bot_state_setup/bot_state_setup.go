package bot_state_setup

import (
	"fmt"
	"strings"

	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

type EventType string
type State = fsm.StateNode
type Registry = fsm.Registry

const (
	NormalGroup    = "normal"
	RecordGroup    = "record"
	KnowledgeGroup = "knowledge"

	PresenceChanged  EventType = "presence-changed"
	BroadcastStarted EventType = "broadcast-started"
	BroadcastStopped EventType = "broadcast-stopped"

	NormalDefaultConversationState = "default-conversation"
	NormalInteractingState         = "interacting"
	RecordWaitingState             = "waiting"
	RecordRecordingState           = "recording"
	KnowledgeQuestioningState      = "questioning"
	KnowledgeThanksForJoiningState = "thanks-for-joining"
)

type stateSetup interface {
	StateGroup
	Name() string
	Initial() *State
	Register(registry *Registry, ctx guard.Context)
}

type Machine interface {
	Start()
	Dispatch(eventType EventType)
	TransitionTo(target *State)
	Current() *State
	IsIn(target *State) bool
}

type StateGroup interface {
	State(path ...string) *State
}

type baseStateGroup struct {
	root   *State
	states map[string]*State
}

func newBaseStateGroup(root *State) baseStateGroup {
	return baseStateGroup{
		root:   root,
		states: make(map[string]*State),
	}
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
	groups []stateSetup
	lookup map[string]StateGroup
}

type machine struct {
	facade *fsm.Facade
}

type Actions struct {
	Normal    NormalEnterActions
	Record    RecordEnterActions
	Knowledge KnowledgeEnterActions
}

func Build(ctx guard.Context, actions Actions) (*Setup, Machine) {
	normal := newNormalStateSetup(actions.Normal)
	record := newRecordStateSetup(actions.Record)
	knowledge := newKnowledgeStateSetup(actions.Knowledge)
	groups := []stateSetup{normal, record, knowledge}
	setup := &Setup{
		groups: groups,
		lookup: make(map[string]StateGroup, len(groups)),
	}
	for _, group := range groups {
		setup.lookup[group.Name()] = group
	}
	machine := &machine{
		facade: fsm.NewConfiguredFacade(func(registry *fsm.Registry) fsm.State {
			for _, module := range setup.groups {
				module.Register(registry, ctx)
			}
			return normal.Initial()
		}),
	}
	return setup, machine
}

func (m *machine) Start() {
	m.facade.Start(nil)
}

func (m *machine) Dispatch(eventType EventType) {
	m.facade.DispatchType(nil, fsm.EventType(eventType))
}

func (m *machine) TransitionTo(target *State) {
	m.facade.TransitionTo(nil, target)
}

func (m *machine) Current() *State {
	s := m.facade.Current()
	if s == nil {
		return nil
	}
	node, ok := s.(*State)
	if !ok {
		panic(fmt.Sprintf("bot_state_setup: unexpected state type %T", s))
	}
	return node
}

func (m *machine) IsIn(target *State) bool {
	return m.facade.IsIn(target)
}

func (s *Setup) State(group string, path ...string) *State {
	stateGroup, ok := s.lookup[group]
	if !ok {
		panic(fmt.Sprintf("bot_state_setup: unknown group %q", group))
	}
	return stateGroup.State(path...)
}
