package event

type Elapsed struct {
	Amount int
	Unit   string
}

func (e Elapsed) Name() string {
	return "elapsed"
}
