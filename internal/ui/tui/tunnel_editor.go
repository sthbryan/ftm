package tui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/ui/tui/views"
)

func (m *Model) handleEditorKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "tab", "down":
		m.moveEditorFocus(1)

	case "shift+tab", "up":
		m.moveEditorFocus(-1)

	case "enter":
		return m.handleEditorEnter()

	case "esc":
		m.State = viewList
		m.editingTunnelID = ""

	case "left", "right":
		m.handleProviderNav(msg.String())

	case "backspace":
		m.eraseInput()

	default:
		m.typeInput(msg.Text)
	}

	return m, nil
}

func (m *Model) moveEditorFocus(delta int) {
	m.EditorFocus = (m.EditorFocus + delta + views.FormStops) % views.FormStops
}

func (m *Model) handleEditorEnter() (tea.Model, tea.Cmd) {
	if m.EditorFocus == views.FormSubmit {
		m.saveTunnel()
		return m, nil
	}

	m.moveEditorFocus(1)
	return m, nil
}

func (m *Model) handleProviderNav(dir string) {
	if m.EditorFocus != views.FormProvider {
		return
	}

	providers := core.AllProviders()

	idx := 0
	for i, p := range providers {
		if p == core.Provider(m.Draft.Provider) {
			idx = i
			break
		}
	}

	if dir == "right" {
		idx = (idx + 1) % len(providers)
	} else {
		idx = (idx - 1 + len(providers)) % len(providers)
	}

	m.Draft.Provider = string(providers[idx])
}

// maxName is far more than a name needs, and keeps a stray paste out.
const maxName = 120

// typeInput adds typed or pasted text to the field with the focus.
func (m *Model) typeInput(text string) {
	switch m.EditorFocus {
	case views.FormName:
		for _, r := range text {
			if unicode.IsPrint(r) && utf8.RuneCountInString(m.Draft.Name) < maxName {
				m.Draft.Name += string(r)
			}
		}

	case views.FormPort:
		for _, r := range text {
			if r >= '0' && r <= '9' && len(m.Draft.Port) < 5 {
				m.Draft.Port += string(r)
			}
		}
	}
}

func (m *Model) eraseInput() {
	switch m.EditorFocus {
	case views.FormName:
		_, size := utf8.DecodeLastRuneInString(m.Draft.Name)
		m.Draft.Name = m.Draft.Name[:len(m.Draft.Name)-size]

	case views.FormPort:
		m.Draft.Port = m.Draft.Port[:max(len(m.Draft.Port)-1, 0)]
	}
}

func (m *Model) saveTunnel() {
	m.Draft.Name = strings.TrimSpace(m.Draft.Name)
	if m.Draft.Name == "" {
		m.EditorFocus = views.FormName
		m.showProblem(i18n.T("name_required"))
		return
	}
	if port := parsePort(m.Draft.Port); port < 1 || port > 65535 {
		m.EditorFocus = views.FormPort
		m.showProblem(i18n.T("port_invalid"))
		return
	}

	if m.editingTunnelID != "" {
		m.updateTunnel()
	} else {
		m.createTunnel()
	}
}

func (m *Model) updateTunnel() {
	ctx, cancel := m.call()
	defer cancel()
	saveErr := m.App.UpdateTunnel(ctx, m.editingTunnelID, TunnelInput{
		Name:      m.Draft.Name,
		Provider:  core.Provider(m.Draft.Provider),
		LocalPort: parsePort(m.Draft.Port),
	})
	m.editingTunnelID = ""
	m.refreshItems()
	m.State = viewList

	if saveErr != nil {
		m.showProblem(i18n.T("error_saving_config") + ": " + saveErr.Error())
	} else {
		m.showMessage(i18n.T("tunnel_updated"))
	}
}

func (m *Model) createTunnel() {
	ctx, cancel := m.call()
	defer cancel()
	saveErr := m.App.CreateTunnel(ctx, TunnelInput{
		Name:      m.Draft.Name,
		Provider:  core.Provider(m.Draft.Provider),
		LocalPort: parsePort(m.Draft.Port),
	})
	m.refreshItems()
	m.State = viewList

	if saveErr != nil {
		m.showProblem(i18n.T("error_saving_config") + ": " + saveErr.Error())
	} else {
		m.showMessage(i18n.T("tunnel_added"))
	}
}

func parsePort(s string) int {
	var port int
	for _, c := range s {
		port = port*10 + int(c-'0')
	}
	return port
}
