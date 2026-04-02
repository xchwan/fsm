package bot_state_setup

import (
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

type ID string

type EventType fsm.EventType
type State = fsm.Node[ID]
type Registry = fsm.Registry[ID]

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

type Hooks struct {
	ResetDefaultReplyIndex func()
	ResetInteractingReply  func()
	ResetRecordBuffer      func()
	ResetQuestioning       func()
	ResetThanksForJoining  func()
}

func Build(ctx guard.Context, hooks Hooks) *Registry {
	r := fsm.NewRegistry[ID]()
	registerNormalStates(r, hooks, ctx)
	registerRecordStates(r, hooks, ctx)
	registerKnowledgeStates(r, hooks)
	return r
}
