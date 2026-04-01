package guard

type Always struct{}

func (Always) Allow(_ Context) bool {
	return true
}
