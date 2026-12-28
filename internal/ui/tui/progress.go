package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/provider"
	"github.com/sthbryan/ftm/internal/ui/tui/views"
)

// spinInterval is how often a spinner turns.
const spinInterval = 120 * time.Millisecond

type (
	spinMsg  struct{}
	clockMsg struct{}
)

// busy says whether something on screen is in progress.
func (m *Model) busy() bool {
	if m.updating {
		return true
	}
	for _, item := range m.Items {
		if ti, ok := item.(TunnelItem); ok && m.phase(ti).Busy() {
			return true
		}
	}
	return false
}

// spinCmd turns the spinners while something is in progress. Nothing is
// scheduled otherwise, so an idle screen sleeps.
func (m *Model) spinCmd() tea.Cmd {
	if m.spinning || m.still || !m.busy() {
		return nil
	}
	m.spinning = true
	return tea.Tick(spinInterval, func(time.Time) tea.Msg { return spinMsg{} })
}

// clockCmd wakes up when a minute on screen changes: only an open table has
// any, and only the chosen one shows them.
func (m *Model) clockCmd() tea.Cmd {
	if m.clocking || m.page() != viewList {
		return nil
	}
	item, ok := m.selectedItem()
	if !ok || m.phase(item) != views.Open {
		return nil
	}
	wait := untilNextMinute(time.Now(), item.Status)
	if wait <= 0 {
		return nil
	}
	m.clocking = true
	return tea.Tick(wait, func(time.Time) tea.Msg { return clockMsg{} })
}

// untilNextMinute is how long the times of an open table stay right.
func untilNextMinute(now time.Time, status core.TunnelStatus) time.Duration {
	wait := time.Duration(0)
	sooner := func(d time.Duration) {
		// A little late rather than a little early, or it wakes up twice.
		if d += 50 * time.Millisecond; wait == 0 || d < wait {
			wait = d
		}
	}
	if status.StartedAt > 0 {
		sooner(time.Minute - now.Sub(time.UnixMilli(status.StartedAt))%time.Minute)
	}
	if status.ExpiresAt > 0 {
		if left := time.UnixMilli(status.ExpiresAt).Sub(now); left > 0 {
			sooner(left % time.Minute)
		}
	}
	return wait
}

// followInstall keeps which connections wait for their provider. The backend
// only says it once, as a state of the connection, and says the next state
// when the download ends one way or the other.
func (m *Model) followInstall(status core.TunnelStatus) {
	if status.State != core.TunnelStateInstall && status.State != core.TunnelStateDownload {
		delete(m.installs, status.ID)
		return
	}
	if m.installs == nil {
		m.installs = make(map[string]bool)
	}
	m.installs[status.ID] = true
}

func (m *Model) handleDownloadProgress(msg downloadProgressMsg) (tea.Model, tea.Cmd) {
	id := core.Provider(msg.Name)
	if msg.Done || msg.Error != nil {
		delete(m.downloads, id)
		return m, nil
	}
	if m.downloads == nil {
		m.downloads = make(map[core.Provider]provider.DownloadProgress)
	}
	m.downloads[id] = provider.DownloadProgress(msg)
	return m, nil
}
