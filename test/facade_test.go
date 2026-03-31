package test

import (
	"reflect"
	"testing"

	fsm "github.com/waterball/fsm/internal/fsm"
)

type testState struct {
	name   string
	parent fsm.State
	log    *[]string
}

func (s *testState) Parent() fsm.State {
	return s.parent
}

func (s *testState) Enter(_ any) {
	*s.log = append(*s.log, "enter:"+s.name)
}

func (s *testState) Exit(_ any) {
	*s.log = append(*s.log, "exit:"+s.name)
}

func TestFacadeStartDispatchAndReset(t *testing.T) {
	var log []string

	root := &testState{name: "root", log: &log}
	idle := &testState{name: "idle", parent: root, log: &log}
	running := &testState{name: "running", parent: root, log: &log}

	machine := fsm.NewFacade(
		idle,
		fsm.Transition{From: idle, Event: fsm.EventType("run"), To: running},
	)

	machine.Start(nil)
	machine.Start(nil)

	wantStartLog := []string{"enter:root", "enter:idle"}
	if !reflect.DeepEqual(log, wantStartLog) {
		t.Fatalf("unexpected start log: got %v want %v", log, wantStartLog)
	}

	if machine.Current() != idle {
		t.Fatalf("unexpected current state after start")
	}

	if !machine.IsIn(root) || !machine.IsIn(idle) {
		t.Fatalf("expected machine to be in root and idle")
	}

	machine.DispatchType(nil, fsm.EventType("run"))

	wantDispatchLog := []string{
		"enter:root",
		"enter:idle",
		"exit:idle",
		"enter:running",
	}
	if !reflect.DeepEqual(log, wantDispatchLog) {
		t.Fatalf("unexpected dispatch log: got %v want %v", log, wantDispatchLog)
	}

	if machine.Current() != running {
		t.Fatalf("unexpected current state after dispatch")
	}

	active := machine.ActiveStates()
	wantActive := []fsm.State{root, running}
	if !reflect.DeepEqual(active, wantActive) {
		t.Fatalf("unexpected active states: got %v want %v", active, wantActive)
	}

	machine.Reset(nil)

	wantResetLog := []string{
		"enter:root",
		"enter:idle",
		"exit:idle",
		"enter:running",
		"exit:running",
		"exit:root",
		"enter:root",
		"enter:idle",
	}
	if !reflect.DeepEqual(log, wantResetLog) {
		t.Fatalf("unexpected reset log: got %v want %v", log, wantResetLog)
	}

	if machine.Current() != idle {
		t.Fatalf("unexpected current state after reset")
	}
}

func TestFacadeTransitionToCrossesHierarchy(t *testing.T) {
	var log []string

	root := &testState{name: "root", log: &log}
	parentA := &testState{name: "parentA", parent: root, log: &log}
	childA := &testState{name: "childA", parent: parentA, log: &log}
	parentB := &testState{name: "parentB", parent: root, log: &log}
	childB := &testState{name: "childB", parent: parentB, log: &log}

	machine := fsm.NewFacade(childA)
	machine.Start(nil)
	machine.TransitionTo(nil, childB)

	want := []string{
		"enter:root",
		"enter:parentA",
		"enter:childA",
		"exit:childA",
		"exit:parentA",
		"enter:parentB",
		"enter:childB",
	}
	if !reflect.DeepEqual(log, want) {
		t.Fatalf("unexpected transition log: got %v want %v", log, want)
	}
}
