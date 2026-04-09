package fsm

type Guard interface {
	Allow(ctx any) bool
}

type and struct{ guards []Guard }
type or struct{ guards []Guard }
type not struct{ guard Guard }

func And(gs ...Guard) Guard { return and{gs} }
func Or(gs ...Guard) Guard  { return or{gs} }
func Not(g Guard) Guard     { return not{g} }

func (a and) Allow(ctx any) bool {
	for _, g := range a.guards {
		if !g.Allow(ctx) {
			return false
		}
	}
	return true
}

func (o or) Allow(ctx any) bool {
	for _, g := range o.guards {
		if g.Allow(ctx) {
			return true
		}
	}
	return false
}

func (n not) Allow(ctx any) bool {
	return !n.guard.Allow(ctx)
}
