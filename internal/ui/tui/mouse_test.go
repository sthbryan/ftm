package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/ui/tui/views"
)

// clickOn clicks the last place on screen that says text.
func clickOn(t *testing.T, m *Model, text string) tea.Cmd {
	t.Helper()
	x, y := -1, -1
	for row, line := range strings.Split(screen(m), "\n") {
		if at := strings.LastIndex(line, text); at >= 0 {
			x, y = len([]rune(line[:at])), row
		}
	}
	if x < 0 {
		t.Fatalf("%q is not on screen:\n%s", text, screen(m))
	}
	_, cmd := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	return cmd
}

func TestClickingAConnectionSelectsIt(t *testing.T) {
	m := modelWithTunnels(t, "First", "Second", "Third")
	for want, name := range []string{"First", "Second", "Third"} {
		m.Cursor = (want + 1) % 3
		clickOn(t, m, name)
		if m.Cursor != want {
			t.Errorf("clicking %s selected %d, want %d", name, m.Cursor, want)
		}
	}
}

func TestClickingNothingDoesNothing(t *testing.T) {
	m := modelWithTunnels(t, "First", "Second")
	screen(m)
	m.Update(tea.MouseClickMsg{X: 10, Y: 20, Button: tea.MouseLeft})
	if m.Cursor != 0 || m.State != viewList {
		t.Errorf("Cursor = %d, State = %v after clicking an empty part", m.Cursor, m.State)
	}
}

func TestClickingAKeyPressesIt(t *testing.T) {
	m := modelWithTunnels(t, "First")
	clickOn(t, m, i18n.T("delete"))
	if m.State != viewConfirm || m.pendingName != "First" {
		t.Fatalf("State = %v, pending %q, want the question about First", m.State, m.pendingName)
	}

	clickOn(t, m, i18n.T("confirm_keep"))
	if m.State != viewList || len(m.Items) != 1 {
		t.Fatalf("State = %v, %d connections, want everything as it was", m.State, len(m.Items))
	}

	clickOn(t, m, i18n.T("settings"))
	if m.State != viewSettings {
		t.Errorf("State = %v, want the settings", m.State)
	}
}

func TestAModalCoversWhatIsBehindIt(t *testing.T) {
	m := modelWithTunnels(t, "First", "Second")
	screen(m)
	row := m.hits
	m.handleListDelete()
	screen(m)
	for _, h := range row {
		if h.Kind == views.HitTable && h.Index == 1 {
			m.Update(tea.MouseClickMsg{X: h.X, Y: h.Y, Button: tea.MouseLeft})
		}
	}
	if m.Cursor != 0 || m.State != viewConfirm {
		t.Errorf("Cursor = %d, State = %v: a click went through the modal", m.Cursor, m.State)
	}
}

func TestClickingSettingsChangesThem(t *testing.T) {
	m := modelWithTunnels(t, "First")
	m.openSettings()
	before := m.SettingsView.NotificationsEnabled
	clickOn(t, m, i18n.T("enable_notifications"))
	if m.SettingsView.NotificationsEnabled == before {
		t.Error("clicking the notifications did not switch them")
	}
}

func TestClickingCloseAsksWhenThereArePlayers(t *testing.T) {
	m := modelWithTunnels(t, "First")
	id := m.Items[0].(TunnelItem).Tunnel.ID
	setStatus(m, core.TunnelStatus{ID: id, State: core.TunnelStateOnline, PublicURL: "https://a.example", ActiveSessions: 2})
	clickOn(t, m, i18n.T("close_table"))
	if m.State != viewConfirm || m.pendingConfirm != confirmCloseTunnel {
		t.Errorf("State = %v, want the question about closing", m.State)
	}
}
