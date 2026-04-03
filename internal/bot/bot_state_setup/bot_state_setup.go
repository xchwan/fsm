package bot_state_setup

import (
	"fmt"
	"strings"

	"github.com/xchwan/fsm/internal/bot/bot_state"
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/bot/bot_guard"
)

// Re-export core types so group setups within this package don't need to import bot_state.
type State = bot_state.State
type EventType = bot_state.EventType
type BotState = bot_state.BotState

const (
	PresenceChanged  = bot_state.PresenceChanged
	BroadcastStarted = bot_state.BroadcastStarted
	BroadcastStopped = bot_state.BroadcastStopped
)

const (
	NormalGroup        = "normal"
	RecordGroup        = "record"
	KnowledgeKingGroup = "knowledge"

	NormalDefaultConversationState     = "default-conversation"
	NormalInteractingState             = "interacting"
	RecordWaitingState                 = "waiting"
	RecordRecordingState               = "recording"
	KnowledgeKingQuestioningState      = "questioning"
	KnowledgeKingThanksForJoiningState = "thanks-for-joining"
)

// Registrar wraps fsm.Facade during group registration so group setups
// work with bot_state_setup types only and never import the fsm package.
type Registrar struct {
	facade *fsm.Facade
	ctx    bot_guard.GuardContext
}

func (r *Registrar) NewState(parent *State, onEnter func()) *State {
	if parent == nil {
		return r.facade.NewState(nil, onEnter)
	}
	return r.facade.NewState(parent, onEnter)
}

func (r *Registrar) AddTransition(from *State, event EventType, to *State, guard func() bool) {
	r.facade.AddTransition(from, fsm.EventType(event), to, guard)
}

type BotStateSetup interface {
	StateGroup
	Name() string
	Initial() *State
	Register(r *Registrar)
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

// Resettable is implemented by group setups that need cleanup when transitioning back to normal.
type Resettable interface {
	CleanupForNormal()
}

// KnowledgeKingEntrance is implemented by the KnowledgeKing group setup.
type KnowledgeKingEntrance interface {
	EnterKnowledgeKing() []string
}

// RecordEntrance is implemented by the Record group setup.
type RecordEntrance interface {
	StartRecording(setup *Setup, authorID string)
}

type Setup struct {
	botStateSetups []BotStateSetup
	lookup         map[string]StateGroup
	facade         *fsm.Facade
	handlers       map[*State]BotState
	ctx            bot_guard.GuardContext
}

func Build(ctx bot_guard.GuardContext, initial BotStateSetup, rest ...BotStateSetup) *Setup {
	botStateSetups := append([]BotStateSetup{initial}, rest...)
	setup := &Setup{
		botStateSetups: botStateSetups,
		lookup:         make(map[string]StateGroup, len(botStateSetups)),
		handlers:       make(map[*State]BotState),
		ctx:            ctx,
	}
	for _, botStateSetup := range botStateSetups {
		setup.lookup[botStateSetup.Name()] = botStateSetup
	}
	setup.facade = fsm.NewConfiguredFacade(func(f *fsm.Facade) fsm.State {
		r := &Registrar{facade: f, ctx: ctx}
		for _, botStateSetup := range setup.botStateSetups {
			botStateSetup.Register(r)
		}
		return initial.Initial()
	})
	return setup
}

func (s *Setup) Bind(state *State, handler BotState) {
	s.handlers[state] = handler
}

func (s *Setup) CurrentHandler() BotState {
	handler, ok := s.handlers[s.Current()]
	if ok {
		return handler
	}
	return bot_state.BaseState{}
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

func (s *Setup) ResetToNormal() {
	for _, g := range s.botStateSetups {
		if r, ok := g.(Resettable); ok {
			r.CleanupForNormal()
		}
	}
	if s.ctx.OnlineCount() >= 10 {
		s.TransitionTo(s.State(NormalGroup, NormalInteractingState))
		return
	}
	s.TransitionTo(s.State(NormalGroup, NormalDefaultConversationState))
}

func (s *Setup) EnterKnowledgeKing() []string {
	for _, g := range s.botStateSetups {
		if e, ok := g.(KnowledgeKingEntrance); ok {
			s.TransitionTo(s.State(KnowledgeKingGroup, KnowledgeKingQuestioningState))
			return e.EnterKnowledgeKing()
		}
	}
	return nil
}

func (s *Setup) StartRecording(authorID string) {
	for _, g := range s.botStateSetups {
		if e, ok := g.(RecordEntrance); ok {
			e.StartRecording(s, authorID)
			return
		}
	}
}

func (s *Setup) State(group string, path ...string) *State {
	stateGroup, ok := s.lookup[group]
	if !ok {
		panic(fmt.Sprintf("bot_state_setup: unknown group %q", group))
	}
	return stateGroup.State(path...)
}
