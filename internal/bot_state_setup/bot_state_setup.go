package bot_state_setup

import (
	"fmt"
	"strings"

	"github.com/xchwan/fsm/internal/bot_data"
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

// BotContext exposes only cross-state coordination and platform operations.
// State-specific data is injected directly into each state.
type BotContext interface {
	PlatformMemberIsAdmin(userID string) bool
	ConsumeQuota(cost int) bool
	BroadcastActive() bool
	OnlineMentions() []string
	Transition(target *State)
	State(group string, path ...string) *State
	Dispatch(eventType EventType)
	RefreshNormalMode()
	ResetToNormal()
	EnterKnowledgeKing() []string
	StartRecording(authorID string)
}

type BotState interface {
	OnLogin(b BotContext, userID string) []string
	OnLogout(b BotContext, userID string) []string
	OnMessage(b BotContext, authorID, content string, tags []string) []string
	OnPost(b BotContext, id, authorID, title, content string, tags []string) []string
	OnGoBroadcasting(b BotContext, speakerID string) []string
	OnSpeak(b BotContext, speakerID, content string) []string
	OnStopBroadcasting(b BotContext, speakerID string) []string
	OnElapsed(b BotContext, amount int, unit string) []string
}

type BaseState struct{}

func (h BaseState) OnLogin(_ BotContext, _ string) []string  { return nil }
func (h BaseState) OnLogout(_ BotContext, _ string) []string { return nil }

func (h BaseState) OnMessage(_ BotContext, authorID, content string, tags []string) []string {
	return []string{bot_data.FormatChat(authorID, content, tags)}
}

func (h BaseState) OnPost(_ BotContext, _ string, authorID, title, content string, tags []string) []string {
	return []string{bot_data.FormatPost(authorID, title, content, tags)}
}

func (h BaseState) OnGoBroadcasting(_ BotContext, speakerID string) []string {
	return []string{bot_data.FormatBroadcastStart(speakerID)}
}

func (h BaseState) OnSpeak(_ BotContext, speakerID, content string) []string {
	return []string{bot_data.FormatSpeak(speakerID, content)}
}

func (h BaseState) OnStopBroadcasting(_ BotContext, speakerID string) []string {
	return []string{bot_data.FormatBroadcastStop(speakerID)}
}

func (h BaseState) OnElapsed(_ BotContext, amount int, unit string) []string {
	return []string{bot_data.FormatElapsed(amount, unit)}
}

func ContainsBot(tags []string) bool {
	for _, tag := range tags {
		if tag == "bot" {
			return true
		}
	}
	return false
}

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
	groups   []Group
	lookup   map[string]StateGroup
	facade   *fsm.Facade
	handlers map[*State]BotState
}

func Build(ctx guard.GuardContext, initial Group, rest ...Group) *Setup {
	groups := append([]Group{initial}, rest...)
	setup := &Setup{
		groups:   groups,
		lookup:   make(map[string]StateGroup, len(groups)),
		handlers: make(map[*State]BotState),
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

func (s *Setup) Bind(state *State, handler BotState) {
	s.handlers[state] = handler
}

func (s *Setup) CurrentHandler() BotState {
	handler, ok := s.handlers[s.Current()]
	if ok {
		return handler
	}
	return BaseState{}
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
