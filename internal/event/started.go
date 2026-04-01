package event

type Started struct {
	Time  string `json:"time"`
	Quota int    `json:"quota"`
}

func (e Started) Name() string {
	return "started"
}
