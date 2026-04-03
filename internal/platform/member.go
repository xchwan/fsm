package platform

import "errors"

var (
	ErrAlreadyLoggedIn  = errors.New("member already logged in")
	ErrAlreadyLoggedOut = errors.New("member already logged out")
)

type Member struct {
	id       string
	isAdmin  bool
	loggedIn bool
}

func NewMember(id string, isAdmin bool) *Member {
	return &Member{id: id, isAdmin: isAdmin}
}

func (m *Member) ID() string {
	return m.id
}

func (m *Member) IsAdmin() bool {
	return m.isAdmin
}

func (m *Member) Login() error {
	if m.loggedIn {
		return ErrAlreadyLoggedIn
	}
	m.loggedIn = true
	return nil
}

func (m *Member) Logout() error {
	if !m.loggedIn {
		return ErrAlreadyLoggedOut
	}
	m.loggedIn = false
	return nil
}

func (m *Member) IsLoggedIn() bool {
	return m.loggedIn
}
