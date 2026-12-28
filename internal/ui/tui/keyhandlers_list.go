package tui

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/platform/clipboard"
	"github.com/sthbryan/ftm/internal/platform/notify"
	"github.com/sthbryan/ftm/internal/platform/open"
	"github.com/sthbryan/ftm/internal/ui/tui/views"
)

func (m *Model) handleListKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.Keys.Up):
		m.moveCursorUp()

	case key.Matches(msg, m.Keys.Down):
		m.moveCursorDown()

	case key.Matches(msg, m.Keys.Settings):
		m.openSettings()
		return m, m.loadProviderSummary()

	case key.Matches(msg, m.Keys.Enter), key.Matches(msg, m.Keys.Toggle):
		return m.handleListToggle()

	case key.Matches(msg, m.Keys.Logs):
		return m.handleListLogs()

	case key.Matches(msg, m.Keys.Copy):
		m.handleListCopy()

	case key.Matches(msg, m.Keys.Web):
		m.openDashboard()

	case key.Matches(msg, m.Keys.Config):
		m.openConfigDir()

	case key.Matches(msg, m.Keys.Add):
		m.startNewTunnel()

	case key.Matches(msg, m.Keys.Edit):
		return m.startEditTunnel()

	case key.Matches(msg, m.Keys.Delete):
		return m.handleListDelete()

	case key.Matches(msg, m.Keys.Update):
		m.askToUpdate()
	}

	return m, nil
}

func (m *Model) moveCursorUp() {
	if m.Cursor > 0 {
		m.Cursor--
	}
}

func (m *Model) moveCursorDown() {
	if m.Cursor < len(m.Items)-1 {
		m.Cursor++
	}
}

// handleListToggle opens the chosen table or closes it. Closing one with
// players in it asks first; an empty one just closes.
func (m *Model) handleListToggle() (tea.Model, tea.Cmd) {
	item, ok := m.selectedItem()
	if !ok || m.phase(item) == views.Installing || m.phase(item) == views.Closing {
		return m, nil
	}
	if !item.Running {
		m.playBeep()
		return m, m.startTunnel(item)
	}
	if item.Status.ActiveSessions > 0 {
		m.ask(confirmCloseTunnel, item.Tunnel.ID, item.Tunnel.Name)
		return m, nil
	}
	m.playBeep()
	return m, m.stopTunnel(item)
}

func (m *Model) handleListLogs() (tea.Model, tea.Cmd) {
	if item, ok := m.selectedItem(); ok {
		m.SelectedTunnel = item.Tunnel.ID
		m.State = viewLogs
		m.updateLogViewport()
	}
	return m, nil
}

func (m *Model) handleListCopy() {
	if item, ok := m.selectedItem(); ok {
		m.copyTunnelURL(item)
	}
}

func (m *Model) startNewTunnel() {
	m.State = viewNewTunnel
	m.EditorFocus = 0
	m.Draft = newDraft()
}

func newDraft() TunnelDraft {
	return TunnelDraft{Provider: string(core.ProviderCloudflared), Port: "30000"}
}

func (m *Model) startEditTunnel() (tea.Model, tea.Cmd) {
	if item, ok := m.selectedItem(); ok {
		if item.Running {
			m.showProblem(i18n.T("error_tunnel_running"))
			return m, nil
		}
		m.State = viewEditTunnel
		m.editingTunnelID = item.Tunnel.ID
		m.EditorFocus = 0
		m.Draft = TunnelDraft{
			ID:       item.Tunnel.ID,
			Name:     item.Tunnel.Name,
			Provider: string(item.Tunnel.Provider),
			Port:     fmt.Sprintf("%d", item.Tunnel.LocalPort),
		}
	}
	return m, nil
}

func (m *Model) handleListDelete() (tea.Model, tea.Cmd) {
	if item, ok := m.selectedItem(); ok {
		m.ask(confirmDeleteTunnel, item.Tunnel.ID, item.Tunnel.Name)
	}
	return m, nil
}

func (m *Model) confirmDelete() (tea.Model, tea.Cmd) {
	id := m.pendingID
	m.cancelModal()

	if id == "" {
		return m, nil
	}

	ctx, cancel := m.call()
	saveErr := m.App.DeleteTunnel(ctx, id)
	cancel()
	m.refreshItems()

	if m.Cursor >= len(m.Items) && m.Cursor > 0 {
		m.Cursor--
	}

	if saveErr != nil {
		m.showProblem(i18n.T("error_saving_config") + ": " + saveErr.Error())
	} else {
		m.showMessage(i18n.T("tunnel_deleted"))
	}

	return m, nil
}

func (m *Model) copyTunnelURL(item TunnelItem) {
	if item.Status.PublicURL != "" {
		if err := clipboard.Write(item.Status.PublicURL); err != nil {
			m.showProblem(i18n.T("copy_failed") + ": " + err.Error())
			return
		}
		m.showMessage(i18n.T("url_copied"))
		return
	}
	m.showProblem(i18n.T("error_no_url"))
}

func (m *Model) openDashboard() {
	if err := openDashboard(m.App); err != nil {
		m.showProblem(i18n.TF("error_dashboard", err.Error()))
		return
	}
	m.showMessage(i18n.T("dashboard_opened"))
}

func (m *Model) openConfigDir() {
	if err := open.Dir(m.App.ConfigDir()); err != nil {
		m.showProblem(i18n.TF("error_config", err.Error()))
		return
	}
	m.showMessage(i18n.T("config_opened"))
}

func (m *Model) playBeep() {
	if m.prefs.Sound {
		_ = notify.PlaySound(notify.SoundInfo)
	}
}
