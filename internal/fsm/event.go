package fsm

type EventType string

type Event interface {
	Type() EventType
}
