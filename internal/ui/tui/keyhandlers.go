package tui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func (m *Model) entersText() bool {
	return m.State == viewNewTunnel || m.State == viewEditTunnel
}

func (m *Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.Keys.ForceQuit) {
		return m, tea.Quit
	}

	if m.entersText() {
		if key.Matches(msg, m.Keys.Back) {
			return m.handleBack()
		}
		return m.handleEditorKey(msg)
	}

	if m.State == viewConfirm || m.State == viewKeys {
		return m.handleModalKey(msg)
	}

	switch {
	case key.Matches(msg, m.Keys.Quit):
		return m.handleQuit()

	case key.Matches(msg, m.Keys.Back):
		return m.handleBack()

	case key.Matches(msg, m.Keys.Help) && m.State == viewList:
		m.State = viewKeys
		return m, nil
	}

	switch m.State {
	case viewList:
		return m.handleListKey(msg)
	case viewLogs:
		return m.handleLogsKey(msg)
	case viewSettings:
		return m.handleSettingsKey(msg)
	}

	return m, nil
}

func (m *Model) handleQuit() (tea.Model, tea.Cmd) {
	if m.State != viewList {
		return m.handleBack()
	}
	// Tables another ftm holds stay open when this one goes.
	if !m.App.Attached() && m.players("") > 0 {
		m.ask(confirmQuit, "", "")
		return m, nil
	}
	return m, tea.Quit
}

func (m *Model) handleBack() (tea.Model, tea.Cmd) {
	if m.State == viewSettings {
		m.saveSettings()
	}
	if m.State != viewList {
		m.State = viewList
		m.editingTunnelID = ""
		m.SettingsView = nil
	}
	return m, nil
}
