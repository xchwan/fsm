package bot_guard

type Always struct{}

func (Always) Allow(_ GuardContext) bool {
	return true
}
