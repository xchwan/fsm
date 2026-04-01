package event

type Logout struct {
	UserID string `json:"userId"`
}

func (e Logout) Name() string {
	return "logout"
}
