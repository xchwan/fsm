package event

type Login struct {
	UserID  string `json:"userId"`
	IsAdmin bool   `json:"isAdmin"`
}

func (e Login) Name() string {
	return "login"
}
