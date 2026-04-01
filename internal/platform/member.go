package platform

import (
	"errors"

	"github.com/waterball/fsm/internal/fsm"
)

var (
	ErrAlreadyLoggedIn  = errors.New("member already logged in")
	ErrAlreadyLoggedOut = errors.New("member already logged out")
)

const (
	eventLogin  fsm.EventType = "login"
	eventLogout fsm.EventType = "logout"
)

type memberState struct {
	name   string
	parent fsm.State
}

func (s *memberState) Parent() fsm.State {
	return s.parent
}

func (s *memberState) Enter(_ any) {}

func (s *memberState) Exit(_ any) {}

type Member struct {
	id        string
	isAdmin   bool
	loggedOut *memberState
	loggedIn  *memberState
	machine   *fsm.Facade
}

func NewMember(id string, isAdmin bool) *Member {
	loggedOut := &memberState{name: "logged_out"}
	loggedIn := &memberState{name: "logged_in"}

	return &Member{
		id:        id,
		isAdmin:   isAdmin,
		loggedOut: loggedOut,
		loggedIn:  loggedIn,
		machine: fsm.NewFacade(
			loggedOut,
			fsm.Transition{From: loggedOut, Event: eventLogin, To: loggedIn},
			fsm.Transition{From: loggedIn, Event: eventLogout, To: loggedOut},
		),
	}
}

func (m *Member) ID() string {
	return m.id
}

func (m *Member) IsAdmin() bool {
	return m.isAdmin
}

func (m *Member) Login() error {
	if m.IsLoggedIn() {
		return ErrAlreadyLoggedIn
	}

	m.machine.DispatchType(nil, eventLogin)
	return nil
}

func (m *Member) Logout() error {
	if !m.IsLoggedIn() {
		return ErrAlreadyLoggedOut
	}

	m.machine.DispatchType(nil, eventLogout)
	return nil
}

func (m *Member) IsLoggedIn() bool {
	return m.machine.Current() == m.loggedIn
}
