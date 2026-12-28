package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/supervisor"
	"github.com/sthbryan/ftm/internal/ui/tui/views"
)

func editorWith(t *testing.T, focus int) *Model {
	t.Helper()

	m := modelWithTunnel(t, "t1", "Foundry VTT")
	m.State = viewNewTunnel
	m.EditorFocus = focus

	return m
}

func TestArrowsMoveBetweenFields(t *testing.T) {
	m := editorWith(t, 0)

	m.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})
	if m.EditorFocus != 1 {
		t.Errorf("down left the focus on %d, want 1", m.EditorFocus)
	}

	m.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})
	if m.EditorFocus != 0 {
		t.Errorf("up left the focus on %d, want 0", m.EditorFocus)
	}
}

func TestFocusWrapsAroundAndNeverStopsOnNothing(t *testing.T) {
	m := editorWith(t, 0)

	seen := make(map[int]bool)
	for i := 0; i < views.FormStops; i++ {
		seen[m.EditorFocus] = true
		m.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})
	}

	if m.EditorFocus != 0 {
		t.Errorf("a full cycle ended on %d, want back at 0", m.EditorFocus)
	}
	for stop := 0; stop < views.FormStops; stop++ {
		if !seen[stop] {
			t.Errorf("focus %d is never reachable", stop)
		}
	}
}

func TestUpFromTheFirstFieldWrapsToSubmit(t *testing.T) {
	m := editorWith(t, 0)

	m.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})

	if m.EditorFocus != views.FormSubmit {
		t.Errorf("focus = %d, want the submit button at %d", m.EditorFocus, views.FormSubmit)
	}
}

func TestArrowsStillChangeTheProvider(t *testing.T) {
	m := editorWith(t, 1)
	m.Draft.Provider = "cloudflared"

	m.handleKey(tea.KeyPressMsg{Code: tea.KeyRight})

	if m.Draft.Provider == "cloudflared" {
		t.Error("right did not move to the next provider")
	}
	if m.EditorFocus != 1 {
		t.Errorf("changing the provider moved the focus to %d", m.EditorFocus)
	}
}

func TestFirstArrowMovesEvenFromAnUnknownProvider(t *testing.T) {
	m := editorWith(t, 1)
	m.Draft.Provider = "localtunnel"

	m.handleKey(tea.KeyPressMsg{Code: tea.KeyRight})

	if m.Draft.Provider == "localtunnel" {
		t.Fatal("the first press was swallowed rewriting the provider")
	}
	if m.Draft.Provider != string(core.AllProviders()[1]) {
		t.Errorf("provider = %q, want the second in the list", m.Draft.Provider)
	}
}

func TestProviderSelectorReachesEveryProvider(t *testing.T) {
	m := editorWith(t, 1)
	m.Draft.Provider = string(core.AllProviders()[0])

	seen := map[string]bool{}
	for range core.AllProviders() {
		seen[m.Draft.Provider] = true
		m.handleKey(tea.KeyPressMsg{Code: tea.KeyRight})
	}

	for _, provider := range core.AllProviders() {
		if !seen[string(provider)] {
			t.Errorf("%q is never reachable in the editor", provider)
		}
	}
}

func TestEveryOfferedProviderCanActuallyStart(t *testing.T) {
	manager := supervisor.NewManager()

	for _, provider := range core.AllProviders() {
		if err := manager.Start(core.TunnelConfig{ID: "x", Provider: provider}); err != nil {
			if strings.Contains(err.Error(), "unknown provider") {
				t.Errorf("the editor offers %q but the manager cannot start it", provider)
			}
		}
		_ = manager.Stop("x")
	}
}

func TestNamesTakeAnyLetterAndEraseItWhole(t *testing.T) {
	m := editorWith(t, views.FormName)

	for _, r := range "Peña é" {
		m.handleKey(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	if m.Draft.Name != "Peña é" {
		t.Fatalf("Name = %q, want what was typed", m.Draft.Name)
	}
	m.handleKey(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.Draft.Name != "Peña " {
		t.Errorf("Name = %q, want the last letter gone and nothing broken", m.Draft.Name)
	}
}

func TestPastingGoesToTheFocusedField(t *testing.T) {
	m := editorWith(t, views.FormName)
	m.Update(tea.PasteMsg{Content: "Curse of\nStrahd"})
	if m.Draft.Name != "Curse ofStrahd" {
		t.Errorf("Name = %q, want the paste without its line break", m.Draft.Name)
	}

	m.EditorFocus, m.Draft.Port = views.FormPort, ""
	m.Update(tea.PasteMsg{Content: "port 30001!"})
	if m.Draft.Port != "30001" {
		t.Errorf("Port = %q, want only the digits", m.Draft.Port)
	}
}

func TestABadPortIsNotSaved(t *testing.T) {
	for _, port := range []string{"", "0", "65536", "99999"} {
		m := editorWith(t, views.FormSubmit)
		m.Draft = TunnelDraft{Name: "Ravenloft", Provider: string(core.ProviderCloudflared), Port: port}
		m.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})

		if m.State != viewNewTunnel || !m.problem {
			t.Errorf("port %q: State = %v, problem = %v, want the form to say so", port, m.State, m.problem)
		}
		if m.EditorFocus != views.FormPort {
			t.Errorf("port %q: the focus went to %d, want the port", port, m.EditorFocus)
		}
	}
}
