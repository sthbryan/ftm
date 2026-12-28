package main

import "testing"

func TestQuittingAsksOnlyWithPlayersIn(t *testing.T) {
	players, asked := 0, 0
	l := &leaving{players: func() int { return players }, ask: func(n int) { asked = n }}

	if !l.allowed() || asked != 0 {
		t.Fatalf("with nobody in: asked about %d", asked)
	}
	players = 3
	if l.allowed() || asked != 3 {
		t.Fatalf("with 3 in: asked about %d, and it must wait for the answer", asked)
	}
	l.confirmed.Store(true)
	if !l.allowed() {
		t.Fatal("it asked again after the answer")
	}
	if !(&leaving{}).allowed() {
		t.Fatal("a window attached to another ftm has nothing to close")
	}
}

func TestNoticesComeFromTheSystemUnlessTheWindowIsInFront(t *testing.T) {
	c := &appCore{}
	if !c.nativeNotifications() {
		t.Error("behind Foundry: no notice")
	}
	c.watched.Store(true)
	if c.nativeNotifications() {
		t.Error("in front: a second notice")
	}
	c.watched.Store(false)
	c.leaving.Store(true)
	if c.nativeNotifications() {
		t.Error("quitting: a notice for each table it closes")
	}
}
