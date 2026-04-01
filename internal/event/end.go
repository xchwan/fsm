package event

type End struct{}

func (e End) Name() string {
	return "end"
}
