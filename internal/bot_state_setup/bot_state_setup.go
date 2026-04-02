package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

type ID string

type EventType fsm.EventType

const (
	Normal              ID = "normal"
	DefaultConversation ID = "default-conversation"
	Interacting         ID = "interacting"
	Record              ID = "record"
	RecordWaiting       ID = "record-waiting"
	Recording           ID = "recording"
	Knowledge           ID = "knowledge"
	Questioning         ID = "questioning"
	ThanksForJoining    ID = "thanks-for-joining"

	PresenceChanged  EventType = "presence-changed"
	BroadcastStarted EventType = "broadcast-started"
	BroadcastStopped EventType = "broadcast-stopped"
)

type State struct {
	ID      ID
	parent  fsm.State
	onEnter func()
}

func (s *State) Parent() fsm.State {
	return s.parent
}

func (s *State) Enter(_ any) {
	if s.onEnter != nil {
		s.onEnter()
	}
}

func (s *State) Exit(_ any) {}

type Registry struct {
	states       map[ID]*State
	transitions  []fsm.Transition
	guardContext guard.Context
}

type Hooks struct {
	ResetDefaultReplyIndex func()
	ResetInteractingReply  func()
	ResetRecordBuffer      func()
	ResetQuestioning       func()
	ResetThanksForJoining  func()
}

func NewRegistry(ctx guard.Context) *Registry {
	return &Registry{
		states:       make(map[ID]*State),
		guardContext: ctx,
	}
}

func Build(ctx guard.Context, hooks Hooks) *Registry {
	r := NewRegistry(ctx)
	registerNormalStates(r, hooks)
	registerRecordStates(r, hooks)
	registerKnowledgeStates(r, hooks)
	return r
}

func (r *Registry) AddState(id ID, parent ID, onEnter func()) {
	var parentState fsm.State
	if parent != "" {
		parentState = r.states[parent]
	}

	r.states[id] = &State{
		ID:      id,
		parent:  parentState,
		onEnter: onEnter,
	}
}

func (r *Registry) AddTransition(from ID, event EventType, to ID, condition guard.Guard) {
	r.transitions = append(r.transitions, fsm.Transition{
		From:  r.State(from),
		Event: fsm.EventType(event),
		To:    r.State(to),
		Guard: func(_ any) bool {
			if condition == nil {
				return true
			}
			return condition.Allow(r.guardContext)
		},
	})
}

func (r *Registry) State(id ID) *State {
	return r.states[id]
}

func (r *Registry) Transitions() []fsm.Transition {
	return append([]fsm.Transition(nil), r.transitions...)
}
