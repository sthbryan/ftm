package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/updater"
)

func openTable(t *testing.T, players int) (*Model, string) {
	t.Helper()
	m := modelWithTunnels(t, "Ravenloft")
	id := m.Items[0].(TunnelItem).Tunnel.ID
	setStatus(m, core.TunnelStatus{
		ID: id, Name: "Ravenloft", State: core.TunnelStateOnline,
		PublicURL: "https://a.example", ActiveSessions: players,
	})
	return m, id
}

func pressEnter(m *Model) tea.Cmd {
	_, cmd := m.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	return cmd
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestClosingATableWithPlayersAsksAndSaysHowMany(t *testing.T) {
	for name, press := range map[string]func(*Model) tea.Cmd{
		"enter": pressEnter,
		"t":     func(m *Model) tea.Cmd { return pressKey(m, "t") },
	} {
		m, _ := openTable(t, 3)
		if cmd := press(m); cmd != nil {
			t.Errorf("%s closed a table with players without asking", name)
		}
		if m.State != viewConfirm {
			t.Fatalf("%s: State = %v, want the question", name, m.State)
		}
		if out := screen(m); !strings.Contains(out, i18n.TF("players_in", 3)) {
			t.Errorf("%s: the question does not say how many players are in:\n%s", name, out)
		}
	}
}

func TestClosingAnEmptyTableDoesNotAsk(t *testing.T) {
	m, _ := openTable(t, 0)
	if cmd := pressKey(m, "t"); cmd == nil {
		t.Error("t did not close an empty table")
	}
	if m.State != viewList {
		t.Errorf("State = %v, want no question", m.State)
	}
}

func TestTheSafeAnswerHasTheFocus(t *testing.T) {
	m, _ := openTable(t, 1)
	pressKey(m, "t")
	if cmd := pressEnter(m); cmd != nil {
		t.Error("enter on a question nobody touched closed the table")
	}
	if m.State != viewList {
		t.Errorf("State = %v, want the question gone", m.State)
	}

	pressKey(m, "t")
	m.handleKey(tea.KeyPressMsg{Code: tea.KeyRight})
	if cmd := pressEnter(m); cmd == nil {
		t.Error("enter on the other button did not close the table")
	}
}

func TestAQuestionGoesAwayWhenItsTableCloses(t *testing.T) {
	m, id := openTable(t, 2)
	pressKey(m, "t")
	setStatus(m, core.TunnelStatus{ID: id, State: core.TunnelStateStopped})
	if m.State != viewList {
		t.Errorf("State = %v: still asking about a table that closed", m.State)
	}
}

func TestQuittingAsksOnlyWhilePlayersAreIn(t *testing.T) {
	m, id := openTable(t, 2)
	if isQuit(pressKey(m, "q")) {
		t.Fatal("q quit with players in a table")
	}
	if m.State != viewConfirm || m.pendingConfirm != confirmQuit {
		t.Fatalf("State = %v, want the question about quitting", m.State)
	}
	if !isQuit(pressKey(m, "y")) {
		t.Error("y did not quit")
	}

	pressEscape(m)
	setStatus(m, core.TunnelStatus{ID: id, State: core.TunnelStateOnline})
	if !isQuit(pressKey(m, "q")) {
		t.Error("q asked about a table nobody is in")
	}
}

func TestUpdatingAsksFirst(t *testing.T) {
	m, _ := openTable(t, 0)
	pressKey(m, "u")
	if m.State != viewList {
		t.Fatal("u did something without an update")
	}

	m.UpdateAvailable = &updater.Info{LatestVersion: "9.9.9", Method: updater.MethodSelf}
	if cmd := pressKey(m, "u"); cmd != nil || m.pendingConfirm != confirmUpdate {
		t.Fatalf("u updated without asking")
	}
	pressEscape(m)

	m.UpdateAvailable.Method = updater.MethodHomebrew
	pressKey(m, "u")
	if m.pendingConfirm != noticeUpdate || len(m.modal().Buttons) != 1 {
		t.Error("an ftm from Homebrew was offered to update itself")
	}
	if out := strings.Join(strings.Fields(screen(m)), " "); !strings.Contains(out, "brew") {
		t.Errorf("the notice does not say how to update:\n%s", screen(m))
	}
}

func TestEveryModalFitsAndShowsItsButtons(t *testing.T) {
	for _, lang := range []string{"en", "es", "pt"} {
		t.Run(lang, func(t *testing.T) {
			before := i18n.GetCurrentLang()
			i18n.SetLanguage(lang)
			t.Cleanup(func() { i18n.SetLanguage(before) })

			for _, size := range [][2]int{{120, 32}, {80, 24}, {50, 20}, {40, 14}} {
				m, id := openTable(t, 12)
				m.Width, m.Height = size[0], size[1]
				m.UpdateAvailable = &updater.Info{LatestVersion: "9.9.9", Method: updater.MethodSelf}
				for kind := confirmDeleteTunnel; kind <= noticeUpdate; kind++ {
					m.ask(kind, id, "The Curse of Strahd, second table on Thursdays")
					out := screen(m)
					for _, b := range m.modal().Buttons {
						if !strings.Contains(out, b.Label) {
							t.Errorf("%v question %d hides %q:\n%s", size, kind, b.Label, out)
						}
					}
				}
			}
		})
	}
}
