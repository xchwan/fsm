package fsm

type Transition struct {
	From  State
	Event EventType
	To    State
	Guard Guard
}
