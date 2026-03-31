package fsm

type State interface {
	Parent() State
	Enter(ctx any)
	Exit(ctx any)
}
