package tui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/ui/tui/views"
	"github.com/sthbryan/ftm/internal/updater"
	"github.com/sthbryan/ftm/internal/version"
)

// ask opens a modal over what is on screen, with the focus on its safe
// button.
func (m *Model) ask(kind confirmKind, id, name string) {
	m.pendingConfirm, m.pendingID, m.pendingName = kind, id, name
	m.modalFocus = 0
	m.State = viewConfirm
}

// modal is what the open modal says, or nil when there is none. Its first
// button leaves everything as it is.
func (m *Model) modal() *views.Modal {
	if m.State == viewKeys {
		return m.keysModal()
	}
	if m.State != viewConfirm {
		return nil
	}

	safe := func(label string) views.Button {
		return views.Button{Shortcut: views.Shortcut{Key: "esc", Label: label}}
	}
	yes := func(label string, danger bool) views.Button {
		return views.Button{Shortcut: views.Shortcut{Key: "y", Label: label}, Danger: danger}
	}

	out := &views.Modal{Focus: m.modalFocus}
	add := func(text string) {
		if text != "" {
			out.Body = append(out.Body, text)
		}
	}
	switch m.pendingConfirm {
	case confirmDeleteTunnel:
		out.Title = i18n.T("confirm_delete_title")
		add(playersIn(m.players(m.pendingID)))
		add(i18n.TF("confirm_delete_body", m.pendingName))
		out.Buttons = []views.Button{safe(i18n.T("confirm_keep")), yes(i18n.T("delete"), true)}
	case confirmClearTunnels:
		out.Title = i18n.T("confirm_reset_title")
		add(playersIn(m.players("")))
		add(m.clearTunnelsMessage())
		out.Buttons = []views.Button{safe(i18n.T("cancel")), yes(i18n.T("delete"), true)}
	case confirmCloseTunnel:
		out.Title = i18n.T("stop_title")
		add(playersIn(m.players(m.pendingID)))
		add(i18n.T("stop_body"))
		out.Buttons = []views.Button{safe(i18n.T("keep_open")), yes(i18n.T("close_table"), true)}
	case confirmQuit:
		out.Title = i18n.T("quit_title")
		add(playersIn(m.players("")))
		add(i18n.T("quit_body"))
		out.Buttons = []views.Button{safe(i18n.T("cancel")), yes(i18n.T("quit"), true)}
	case confirmUpdate:
		out.Title = i18n.TF("update_title", m.UpdateAvailable.LatestVersion)
		add(playersIn(m.players("")))
		add(i18n.T("update_body"))
		out.Buttons = []views.Button{safe(i18n.T("update_later")), yes(i18n.T("update_web_button"), false)}
	case noticeUpdate:
		out.Title = i18n.TF("update_out", m.UpdateAvailable.LatestVersion)
		add(i18n.T(m.UpdateAvailable.Method.HintKey()))
		out.Buttons = []views.Button{safe(i18n.T("close"))}
	}
	return out
}

// keysModal is every key of the list, taken from the bindings.
func (m *Model) keysModal() *views.Modal {
	k := m.Keys
	of := func(b key.Binding, label string) views.Shortcut {
		return views.Shortcut{Key: b.Help().Key, Label: label}
	}
	out := &views.Modal{
		Title: i18n.T("keys_title"),
		Groups: []views.Group{
			{Title: i18n.T("keys_table"), Keys: []views.Shortcut{
				of(k.Enter, i18n.T("keys_toggle")),
				of(k.Toggle, i18n.T("close_table")),
				of(k.Copy, i18n.T("copy_link")),
				of(k.Logs, i18n.T("logs")),
				of(k.Edit, i18n.T("edit")),
				of(k.Delete, i18n.T("delete")),
			}},
			{Title: i18n.T("keys_general"), Keys: []views.Shortcut{
				{Key: "↑↓", Label: i18n.T("navigate")},
				of(k.Add, i18n.T("new_connection")),
				of(k.Settings, i18n.T("settings")),
				of(k.Web, i18n.T("keys_web")),
				of(k.Config, i18n.T("keys_config")),
				of(k.Quit, i18n.T("quit")),
			}},
		},
		Buttons: []views.Button{{Shortcut: views.Shortcut{Key: "esc", Label: i18n.T("close")}}},
	}
	if m.UpdateAvailable != nil {
		out.Groups[1].Keys = append(out.Groups[1].Keys, of(k.Update, i18n.T("update_web_button")))
	}

	about := "ftm " + version.Version
	if url := m.App.DashboardURL(); url != "" {
		about += "   " + url
	}
	out.Foot = append(out.Foot, about)
	switch n := m.App.Sessions(); {
	case n == 1:
		out.Foot = append(out.Foot, i18n.T("web_views_one"))
	case n > 1:
		out.Foot = append(out.Foot, i18n.TF("web_views_other", n))
	}
	return out
}

// players counts who is in one connection, or in all of them without an id.
func (m *Model) players(id string) int {
	n := 0
	for _, item := range m.Items {
		if ti, ok := item.(TunnelItem); ok && ti.Running && (id == "" || ti.Tunnel.ID == id) {
			n += ti.Status.ActiveSessions
		}
	}
	return n
}

func playersIn(n int) string {
	switch n {
	case 0:
		return ""
	case 1:
		return i18n.T("players_in_one")
	}
	return i18n.TF("players_in", n)
}

func (m *Model) clearTunnelsMessage() string {
	count := len(m.Items)
	if count == 1 {
		return i18n.T("confirm_reset_body_one")
	}
	return i18n.TF("confirm_reset_body_other", count)
}

func (m *Model) handleModalKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.Keys.Back) || key.Matches(msg, m.Keys.Quit) {
		return m.pressModal(0)
	}
	if m.State == viewKeys && key.Matches(msg, m.Keys.Help) {
		return m.pressModal(0)
	}

	buttons := len(m.modal().Buttons)
	switch msg.String() {
	case "enter", "space":
		return m.pressModal(m.modalFocus)
	case "left", "right", "tab", "shift+tab", "up", "down":
		m.modalFocus = (m.modalFocus + 1) % buttons
	case "y", "Y":
		if buttons > 1 {
			return m.pressModal(1)
		}
	case "n", "N":
		return m.pressModal(0)
	}
	return m, nil
}

// pressModal answers the modal with one of its buttons.
func (m *Model) pressModal(button int) (tea.Model, tea.Cmd) {
	if button == 0 {
		m.cancelModal()
		return m, nil
	}
	id := m.pendingID
	switch m.pendingConfirm {
	case confirmDeleteTunnel:
		return m.confirmDelete()
	case confirmClearTunnels:
		return m.confirmClearTunnels()
	case confirmCloseTunnel:
		m.cancelModal()
		if item, ok := m.itemByID(id); ok && item.Running {
			m.playBeep()
			return m, m.stopTunnel(item)
		}
	case confirmQuit:
		return m, tea.Quit
	case confirmUpdate:
		m.cancelModal()
		m.updating = true
		return m, m.applyUpdateCmd()
	}
	return m, nil
}

// cancelModal goes back to what the modal covered.
func (m *Model) cancelModal() {
	m.State = m.page()
	m.pendingConfirm, m.pendingID, m.pendingName = confirmDeleteTunnel, "", ""
	m.modalFocus = 0
}

// dropStaleModal closes a question that something else already answered, like
// a table that closed on its own while the modal asked about closing it.
func (m *Model) dropStaleModal() {
	if m.State != viewConfirm {
		return
	}
	item, ok := m.itemByID(m.pendingID)
	switch m.pendingConfirm {
	case confirmDeleteTunnel:
		if !ok {
			m.cancelModal()
		}
	case confirmCloseTunnel:
		if !ok || !item.Running {
			m.cancelModal()
		}
	}
}

// askToUpdate asks before an update that restarts ftm, or says how to get it
// when ftm cannot do it itself.
func (m *Model) askToUpdate() {
	if m.UpdateAvailable == nil || m.updating {
		return
	}
	if m.UpdateAvailable.Method != updater.MethodSelf {
		m.ask(noticeUpdate, "", "")
		return
	}
	m.ask(confirmUpdate, "", "")
}
