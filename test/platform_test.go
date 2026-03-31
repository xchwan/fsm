package test

import (
	"errors"
	"testing"

	"github.com/waterball/fsm/internal/platform"
)

func TestPlatformTracksLoggedInMembers(t *testing.T) {
	app := platform.NewPlatform()

	alice, err := app.AddMember("alice")
	if err != nil {
		t.Fatalf("add alice: %v", err)
	}

	bob, err := app.AddMember("bob")
	if err != nil {
		t.Fatalf("add bob: %v", err)
	}

	if alice.IsLoggedIn() || bob.IsLoggedIn() {
		t.Fatalf("members should start logged out")
	}

	if app.LoggedInCount() != 0 {
		t.Fatalf("unexpected logged-in count: got %d want 0", app.LoggedInCount())
	}

	if err := app.Login("alice"); err != nil {
		t.Fatalf("login alice: %v", err)
	}
	if err := app.Login("bob"); err != nil {
		t.Fatalf("login bob: %v", err)
	}

	if app.LoggedInCount() != 2 {
		t.Fatalf("unexpected logged-in count: got %d want 2", app.LoggedInCount())
	}

	if err := app.Logout("alice"); err != nil {
		t.Fatalf("logout alice: %v", err)
	}

	if app.LoggedInCount() != 1 {
		t.Fatalf("unexpected logged-in count: got %d want 1", app.LoggedInCount())
	}
}

func TestMemberRejectsDuplicateLoginStateChanges(t *testing.T) {
	member := platform.NewMember("alice")

	if err := member.Logout(); !errors.Is(err, platform.ErrAlreadyLoggedOut) {
		t.Fatalf("expected already logged out error, got %v", err)
	}

	if err := member.Login(); err != nil {
		t.Fatalf("login: %v", err)
	}

	if err := member.Login(); !errors.Is(err, platform.ErrAlreadyLoggedIn) {
		t.Fatalf("expected already logged in error, got %v", err)
	}
}
