package bot_state_setup

import (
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

type Hooks struct {
	ResetDefaultReplyIndex func()
	ResetInteractingReply  func()
	ResetRecordBuffer      func()
	ResetQuestioning       func()
	ResetThanksForJoining  func()
}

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

func Build(ctx guard.Context, hooks Hooks) (*Setup, Machine) {
	groups := []stateSetup{
		newNormalStateSetup(hooks),
		newRecordStateSetup(hooks),
		newKnowledgeStateSetup(hooks),
	}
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
			return groups[0].Initial()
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
	current, _ := m.facade.Current().(*State)
	return current
}

func (m *machine) IsIn(target *State) bool {
	return m.facade.IsIn(target)
}

func (s *Setup) State(group string, path ...string) *State {
	stateGroup, ok := s.lookup[group]
	if !ok {
		return nil
	}
	return stateGroup.State(path...)
}
