package tui

import (
	"reflect"
	"strings"
	"testing"

	"charm.land/bubbles/v2/key"

	"github.com/sthbryan/ftm/internal/updater"
)

func bindings(k KeyMap) map[string]key.Binding {
	out := make(map[string]key.Binding)

	v := reflect.ValueOf(k)
	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		if binding, ok := v.Field(i).Interface().(key.Binding); ok {
			out[field.Name] = binding
		}
	}

	return out
}

func TestNoKeyIsBoundTwice(t *testing.T) {
	exempt := map[string]bool{"ForceQuit": true}

	owner := make(map[string]string)

	for name, binding := range bindings(DefaultKeys) {
		if exempt[name] {
			continue
		}
		for _, k := range binding.Keys() {
			if previous, taken := owner[k]; taken {
				t.Errorf("key %q is bound to both %s and %s", k, previous, name)
				continue
			}
			owner[k] = name
		}
	}
}

func TestEscapeGoesBackAndDoesNotQuit(t *testing.T) {
	if !containsKey(DefaultKeys.Back, "esc") {
		t.Error("Back is not bound to esc")
	}
	if containsKey(DefaultKeys.Quit, "esc") {
		t.Error("Quit is bound to esc, which makes Escape close the app instead of going back")
	}
}

func TestEveryBindingHasHelp(t *testing.T) {
	for name, binding := range bindings(DefaultKeys) {
		help := binding.Help()
		if help.Key == "" {
			t.Errorf("%s has no help key", name)
		}
		if help.Desc == "" {
			t.Errorf("%s has no help description", name)
		}
	}
}

func TestTheKeyListNamesEveryBinding(t *testing.T) {
	m := modelWithTunnel(t, "t1", "Foundry VTT")
	m.UpdateAvailable = &updater.Info{LatestVersion: "9.9.9"}
	pressKey(m, "?")
	if m.State != viewKeys {
		t.Fatalf("State = %v after ?, want the key list", m.State)
	}

	listed := map[string]bool{}
	for _, group := range m.modal().Groups {
		for _, k := range group.Keys {
			listed[k.Key] = true
		}
	}
	for name, binding := range bindings(DefaultKeys) {
		switch name {
		case "Up", "Down", "Left", "Right", "Back", "ForceQuit", "Help":
			continue // ↑↓ is one entry, and the rest are on the modal itself
		}
		if !listed[binding.Help().Key] {
			t.Errorf("? does not list %s (%q)", name, binding.Help().Key)
		}
	}

	pressKey(m, "?")
	if m.State != viewList {
		t.Errorf("State = %v after a second ?, want the list", m.State)
	}
}

func TestLetterShortcutsExistForTheList(t *testing.T) {
	for _, binding := range []key.Binding{
		DefaultKeys.Logs, DefaultKeys.Copy, DefaultKeys.Add,
		DefaultKeys.Edit, DefaultKeys.Delete, DefaultKeys.Settings,
	} {
		keys := binding.Keys()
		if len(keys) == 0 {
			t.Fatalf("%v has no keys", binding.Help())
		}
		if len(keys[0]) != 1 || !strings.ContainsAny(keys[0], "abcdefghijklmnopqrstuvwxyz") {
			t.Errorf("expected a plain letter shortcut, got %q", keys[0])
		}
	}
}

func containsKey(binding key.Binding, want string) bool {
	for _, k := range binding.Keys() {
		if k == want {
			return true
		}
	}
	return false
}
