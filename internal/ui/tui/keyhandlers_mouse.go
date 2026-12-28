package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/ui/tui/views"
)

// wheelRows is how far one step of the wheel moves the log.
const wheelRows = 3

func (m *Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMotionMsg:
		m.mouseX, m.mouseY = msg.X, msg.Y

	case tea.MouseClickMsg:
		m.mouseX, m.mouseY = msg.X, msg.Y
		if msg.Button == tea.MouseLeft {
			return m.click(msg.X, msg.Y)
		}

	case tea.MouseWheelMsg:
		up, down := msg.Button == tea.MouseWheelUp, msg.Button == tea.MouseWheelDown
		switch {
		case m.State == viewList && up:
			m.moveCursorUp()
		case m.State == viewList && down:
			m.moveCursorDown()
		case m.State == viewLogs && up:
			m.LogViewport.ScrollUp(wheelRows)
		case m.State == viewLogs && down:
			m.LogViewport.ScrollDown(wheelRows)
		}
	}

	return m, nil
}

// click does what is drawn at x, y. The last hit wins: it is the one drawn
// on top.
func (m *Model) click(x, y int) (tea.Model, tea.Cmd) {
	for i := len(m.hits) - 1; i >= 0; i-- {
		if m.hits[i].Contains(x, y) {
			return m.press(m.hits[i])
		}
	}
	return m, nil
}

func (m *Model) press(h views.Hit) (tea.Model, tea.Cmd) {
	switch h.Kind {
	case views.HitTable:
		if m.State == viewList {
			m.Cursor = h.Index
		}

	case views.HitKey:
		if msg, ok := keyPress(h.Key); ok {
			return m.handleKey(msg)
		}

	case views.HitButton:
		return m.pressModal(h.Index)

	case views.HitField:
		m.EditorFocus = h.Index
		if h.Index == views.FormSubmit {
			return m.handleEditorEnter()
		}

	case views.HitProvider:
		m.EditorFocus = views.FormProvider
		if all := core.AllProviders(); h.Index < len(all) {
			m.Draft.Provider = string(all[h.Index])
		}

	case views.HitSetting:
		if m.SettingsView != nil {
			m.SettingsView.Focused = h.Index
			// A language is picked by its name, not by its row.
			if h.Index != views.SettingsLanguage {
				m.handleSettingsSelect()
			}
		}

	case views.HitLanguage:
		if m.SettingsView != nil {
			m.SettingsView.Focused = views.SettingsLanguage
			m.SettingsView.Language = h.Key
			i18n.SetLanguage(h.Key)
		}
	}
	return m, nil
}

// keyPress is the press of a key as it is drawn on the screen. The arrows
// only say what they do.
func keyPress(name string) (tea.KeyPressMsg, bool) {
	switch name {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}, true
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}, true
	}
	if r := []rune(name); len(r) == 1 {
		return tea.KeyPressMsg{Code: r[0], Text: name}, true
	}
	return tea.KeyPressMsg{}, false
}
