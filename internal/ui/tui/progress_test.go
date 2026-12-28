package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/ui/tui/ui"
	"github.com/sthbryan/ftm/internal/ui/tui/views"
)

func phaseOf(m *Model, i int) views.Phase { return m.phase(m.Items[i].(TunnelItem)) }

func TestSpinnersTurnOnlyWhileSomethingIsInProgress(t *testing.T) {
	m := modelWithTunnels(t, "Ravenloft")
	id := m.Items[0].(TunnelItem).Tunnel.ID

	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if m.spinning {
		t.Fatal("a closed table keeps a spinner turning")
	}

	setStatus(m, core.TunnelStatus{ID: id, State: core.TunnelStateStarting})
	if !m.spinning {
		t.Fatal("an opening table did not start the spinner")
	}
	if m.spinCmd() != nil {
		t.Error("a second spinner was scheduled next to the first")
	}

	frame := m.frame
	m.Update(spinMsg{})
	if m.frame != frame+1 || !m.spinning {
		t.Errorf("frame = %d, spinning = %v, want the next turn", m.frame, m.spinning)
	}

	setStatus(m, core.TunnelStatus{ID: id, State: core.TunnelStateOnline, PublicURL: "https://a.example"})
	m.Update(spinMsg{})
	if m.spinning {
		t.Error("the spinner goes on after the table opened")
	}
}

func TestNothingMovesWithoutColour(t *testing.T) {
	m := modelWithTunnels(t, "Ravenloft")
	t.Cleanup(func() { ui.SetProfile(colorprofile.TrueColor) })
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.ASCII})
	setStatus(m, core.TunnelStatus{ID: m.Items[0].(TunnelItem).Tunnel.ID, State: core.TunnelStateStarting})
	if m.spinning {
		t.Error("a terminal without colour got an animation")
	}
}

func TestADownloadShowsItsSizeOnceItIsKnown(t *testing.T) {
	m := modelWithTunnels(t, "Ravenloft")
	item := m.Items[0].(TunnelItem)
	item.Tunnel.Provider = core.ProviderCloudflared
	m.Items[0] = item
	id := item.Tunnel.ID

	setStatus(m, core.TunnelStatus{ID: id, State: core.TunnelStateInstall})
	if phaseOf(m, 0) != views.Installing {
		t.Fatalf("phase = %v, want installing", phaseOf(m, 0))
	}

	// The provider says 0 of 100 before it knows the size.
	m.Update(downloadProgressMsg{Name: "cloudflared", Percent: 10, Total: 100})
	if out := screen(m); strings.Contains(out, "%") || strings.Contains(out, " MB") {
		t.Errorf("a download of unknown size shows one:\n%s", out)
	}

	m.Update(downloadProgressMsg{Name: "cloudflared", Percent: 40, Current: 10 << 20, Total: 40 << 20})
	out := screen(m)
	for _, want := range []string{"25%", i18n.TF("download_size", "10.0", "40.0")} {
		if !strings.Contains(out, want) {
			t.Errorf("the download does not show %q:\n%s", want, out)
		}
	}

	if cmd := pressEnter(m); cmd != nil {
		t.Error("enter did something to a table that is still downloading")
	}

	m.Update(downloadProgressMsg{Name: "cloudflared", Percent: 100, Done: true})
	setStatus(m, core.TunnelStatus{ID: id, State: core.TunnelStateStarting})
	if phaseOf(m, 0) != views.Opening {
		t.Errorf("phase = %v after the download, want opening", phaseOf(m, 0))
	}
}

func TestAFailedDownloadEndsTheLoader(t *testing.T) {
	m := modelWithTunnels(t, "Ravenloft")
	id := m.Items[0].(TunnelItem).Tunnel.ID
	setStatus(m, core.TunnelStatus{ID: id, State: core.TunnelStateInstall})
	setStatus(m, core.TunnelStatus{ID: id, State: core.TunnelStateError, ErrorMessage: "network down"})
	m.Update(spinMsg{})

	if phaseOf(m, 0) != views.Failed || m.spinning {
		t.Fatalf("phase = %v, spinning = %v, want the failure and nothing moving", phaseOf(m, 0), m.spinning)
	}
	if out := screen(m); !strings.Contains(out, "network down") {
		t.Errorf("the pane does not say what failed:\n%s", out)
	}
}

func TestAFailureElsewhereIsAProblemNotASuccess(t *testing.T) {
	m := modelWithTunnels(t, "First", "Second")
	id := m.Items[1].(TunnelItem).Tunnel.ID
	setStatus(m, core.TunnelStatus{ID: id, Name: "Second", State: core.TunnelStateError, ErrorMessage: "boom"})

	out := screen(m)
	if !strings.Contains(out, "! "+i18n.TF("table_stopped", "Second")) {
		t.Errorf("nothing says the second table stopped:\n%s", out)
	}
	if strings.Contains(out, "✓") {
		t.Errorf("a failure is drawn as a success:\n%s", out)
	}
}

func TestTheClockWakesWhenAMinuteChanges(t *testing.T) {
	now := time.Now()
	status := core.TunnelStatus{StartedAt: now.Add(-90 * time.Second).UnixMilli()}
	if got := untilNextMinute(now, status); got < 29*time.Second || got > 31*time.Second {
		t.Errorf("wakes up in %v, want about 30 s", got)
	}
	status.ExpiresAt = now.Add(5*time.Minute + 10*time.Second).UnixMilli()
	if got := untilNextMinute(now, status); got < 9*time.Second || got > 11*time.Second {
		t.Errorf("wakes up in %v, want about 10 s, when a minute less is left", got)
	}
	if got := untilNextMinute(now, core.TunnelStatus{}); got != 0 {
		t.Errorf("wakes up in %v with no time on screen", got)
	}
}
