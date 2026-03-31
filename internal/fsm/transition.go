package fsm

type Transition struct {
	From  State
	Event EventType
	To    State
	Guard func(ctx any) bool
}
