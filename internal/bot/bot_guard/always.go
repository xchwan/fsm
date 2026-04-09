package bot_guard

type Always struct{}

func (Always) Allow(_ any) bool {
	return true
}
