package bot

import (
	"github.com/xchwan/fsm/internal/fsm"
	"github.com/xchwan/fsm/internal/guard"
)

type stateID string

type botEventType fsm.EventType

const (
	stateNormal              stateID = "normal"
	stateDefaultConversation stateID = "default-conversation"
	stateInteracting         stateID = "interacting"
	stateRecord              stateID = "record"
	stateRecordWaiting       stateID = "record-waiting"
	stateRecording           stateID = "recording"
	stateKnowledge           stateID = "knowledge"
	stateQuestioning         stateID = "questioning"
	stateThanksForJoining    stateID = "thanks-for-joining"

	eventPresenceChanged  botEventType = "presence-changed"
	eventBroadcastStarted botEventType = "broadcast-started"
	eventBroadcastStopped botEventType = "broadcast-stopped"
)

type botState struct {
	id      stateID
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

type stateRegistry struct {
	bot         *Bot
	transitions []fsm.Transition
}

func newStateRegistry(bot *Bot) *stateRegistry {
	return &stateRegistry{bot: bot}
}

func (r *stateRegistry) addState(id stateID, parent stateID, onEnter func()) {
	var parentState fsm.State
	if parent != "" {
		parentState = r.bot.states[parent]
	}

	r.bot.states[id] = &botState{
		id:      id,
		parent:  parentState,
		onEnter: onEnter,
	}
}

func (r *stateRegistry) addHandler(id stateID, handler stateHandler) {
	r.bot.handlers[id] = handler
}

func (r *stateRegistry) addTransition(from stateID, event botEventType, to stateID, condition guard.Guard) {
	r.transitions = append(r.transitions, fsm.Transition{
		From:  r.bot.state(from),
		Event: fsm.EventType(event),
		To:    r.bot.state(to),
		Guard: func(_ any) bool {
			if condition == nil {
				return true
			}
			return condition.Allow(r.bot)
		},
	})
}
