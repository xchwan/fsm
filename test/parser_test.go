package test

import (
	"os"
	"reflect"
	"testing"

	"github.com/waterball/fsm/internal/paser"
)

func TestParseLoginLogoutScenario(t *testing.T) {
	file, err := os.Open("testcases/integration-tests/interaction.chit-chat.in")
	if err != nil {
		t.Fatalf("open testcase: %v", err)
	}
	defer file.Close()

	events, err := paser.Parse(file)
	if err != nil {
		t.Fatalf("parse testcase: %v", err)
	}

	if len(events) == 0 {
		t.Fatalf("expected parsed events")
	}

	gotNames := []string{
		events[0].Name(),
		events[1].Name(),
		events[2].Name(),
		events[len(events)-1].Name(),
	}
	wantNames := []string{"started", "login", "login", "end"}
	if !reflect.DeepEqual(gotNames, wantNames) {
		t.Fatalf("unexpected event names: got %v want %v", gotNames, wantNames)
	}

	foundLogout := false
	for _, event := range events {
		if event.Name() == "logout" {
			foundLogout = true
			break
		}
	}
	if !foundLogout {
		t.Fatalf("expected at least one logout event")
	}
}

func TestRunnerAppliesLoginLogoutEvents(t *testing.T) {
	runner := paser.NewRunner()

	events := []paser.Event{
		paser.StartedEvent{Time: "2023-08-07 00:00:00", Quota: 20},
		paser.LoginEvent{UserID: "1", IsAdmin: true},
		paser.LoginEvent{UserID: "2", IsAdmin: false},
		paser.LogoutEvent{UserID: "2"},
		paser.EndEvent{},
	}

	for _, event := range events {
		if err := runner.Apply(event); err != nil {
			t.Fatalf("apply %s: %v", event.Name(), err)
		}
	}

	if runner.LoggedInCount() != 1 {
		t.Fatalf("unexpected logged-in count: got %d want 1", runner.LoggedInCount())
	}
}
