package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/ui/tui/views"
)

func (m *Model) View() tea.View {
	drawn := m.draw()
	m.hits = drawn.Hits

	v := tea.NewView(drawn.Text)
	if drawn.HasCursor {
		v.Cursor = tea.NewCursor(drawn.CursorX, drawn.CursorY)
	}
	v.AltScreen = true
	// All motion, so what is under the mouse can show it.
	v.MouseMode = tea.MouseModeAllMotion
	return v
}

func (m *Model) draw() views.Screen {
	s := views.State{
		Width:    m.Width,
		Height:   m.Height,
		Now:      time.Now(),
		Frame:    m.frame,
		MouseX:   m.mouseX,
		MouseY:   m.mouseY,
		Cursor:   m.Cursor,
		FirstRun: !m.prefs.Onboarded,
		Message:  m.Message,
		Problem:  m.problem,
		Modal:    m.modal(),
	}
	if m.updating {
		s.Message, s.Problem, s.Working = i18n.T("update_applying"), false, true
	}
	if m.UpdateAvailable != nil {
		s.Update = m.UpdateAvailable.LatestVersion
	}
	for _, item := range m.Items {
		if ti, ok := item.(TunnelItem); ok {
			s.Tables = append(s.Tables, m.table(ti))
		}
	}
	if item, ok := m.selectedItem(); ok && item.Tunnel.ID == m.logsID {
		s.Logs = m.logs
	}

	switch m.page() {
	case viewLogs:
		s.Page = views.LogsPage
		w, h := views.LogSize(m.Width, m.Height)
		m.LogViewport.SetWidth(w)
		m.LogViewport.SetHeight(h)
		m.updateLogViewport()
		s.LogView = m.LogViewport.View()
		s.LogBelow = max(m.LogViewport.TotalLineCount()-m.LogViewport.YOffset()-h, 0)
	case viewNewTunnel, viewEditTunnel:
		s.Page = views.FormPage
		s.Form = m.form()
	case viewSettings:
		s.Page = views.SettingsPage
		if m.SettingsView != nil {
			s.Settings = *m.SettingsView
			s.Settings.TunnelCount = len(m.Items)
		}
	}
	return views.Draw(s)
}

// page is the state under the modal, or the state itself when there is none.
func (m *Model) page() viewState {
	switch {
	case m.State == viewConfirm && m.pendingConfirm == confirmClearTunnels:
		return viewSettings
	case m.State == viewConfirm, m.State == viewKeys:
		return viewList
	}
	return m.State
}

func (m *Model) table(ti TunnelItem) views.Table {
	t := views.Table{
		Name:     ti.Tunnel.Name,
		Provider: string(ti.Tunnel.Provider),
		Port:     ti.Tunnel.LocalPort,
		Phase:    m.phase(ti),
		URL:      ti.Status.PublicURL,
		Error:    ti.Status.ErrorMessage,
		Players:  ti.Status.ActiveSessions,
		Visits:   ti.Status.Visitors,
	}
	if ti.Status.StartedAt > 0 {
		t.Since = time.UnixMilli(ti.Status.StartedAt)
	}
	if ti.Status.ExpiresAt > 0 {
		t.Until = time.UnixMilli(ti.Status.ExpiresAt)
	}
	// Providers say 100 of 100 when they start and finish; the size is only
	// real once bytes have arrived.
	if p := m.downloads[ti.Tunnel.Provider]; t.Phase == views.Installing && p.Current > 0 {
		t.Done, t.Total = p.Current, p.Total
	}
	return t
}

func (m *Model) phase(ti TunnelItem) views.Phase {
	if m.installs[ti.Tunnel.ID] {
		return views.Installing
	}
	switch ti.Status.State {
	case core.TunnelStateStarting, core.TunnelStateConnecting:
		return views.Opening
	case core.TunnelStateOnline:
		return views.Open
	case core.TunnelStateStopping:
		return views.Closing
	case core.TunnelStateError, core.TunnelStateTimeout:
		return views.Failed
	}
	return views.Closed
}

func (m *Model) form() views.Form {
	f := views.Form{
		Edit:  m.State == viewEditTunnel,
		Focus: m.EditorFocus,
		Name:  m.Draft.Name,
		Port:  m.Draft.Port,
		Note:  views.ProviderNote(m.Draft.Provider),
	}
	for i, p := range core.AllProviders() {
		f.Providers = append(f.Providers, i18n.ProviderText(string(p)))
		if string(p) == m.Draft.Provider {
			f.Provider = i
		}
	}
	return f
}
