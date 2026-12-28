package tui

import (
	"context"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"

	"github.com/sthbryan/ftm/internal/i18n"
)

// NewModel returns the TUI over b, subscribed to its events. Close ends the
// subscription.
func NewModel(app Backend) *Model {
	logViewport := viewport.New()
	logViewport.SoftWrap = true

	m := &Model{
		App:         app,
		Keys:        DefaultKeys,
		State:       viewList,
		LogViewport: logViewport,
		mouseX:      -1,
		mouseY:      -1,
		Draft:       newDraft(),
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.ctx, m.stopEvents = ctx, cancel
	m.events = app.Events(ctx)

	m.refreshItems()
	m.refreshPrefs()
	m.followSelection()
	if app.Attached() {
		m.showMessage(i18n.T("tui_attached"))
	}
	return m
}

// Close ends the subscription to the backend's events.
func (m *Model) Close() {
	if m.stopEvents != nil {
		m.stopEvents()
	}
}

// refreshItems reads the saved connections and their state again. A failed
// read keeps what is on screen.
func (m *Model) refreshItems() {
	ctx, cancel := m.call()
	defer cancel()
	tunnels, err := m.App.Tunnels(ctx)
	if err != nil {
		return
	}
	chosen, _ := m.selectedItem()
	items := make([]list.Item, 0, len(tunnels))
	for i, t := range tunnels {
		items = append(items, t)
		if t.Tunnel.ID == chosen.Tunnel.ID {
			// A change made elsewhere may move the connection in the list.
			m.Cursor = i
		}
		if t.Running {
			delete(m.installs, t.Tunnel.ID)
		}
	}
	m.Items = items
	if m.Cursor >= len(m.Items) {
		m.Cursor = max(len(m.Items)-1, 0)
	}
}

// refreshPrefs reads the settings again. A failed read keeps the last ones.
func (m *Model) refreshPrefs() {
	ctx, cancel := m.call()
	defer cancel()
	if p, err := m.App.Prefs(ctx); err == nil {
		m.prefs = p
	}
}

func (m *Model) selectedItem() (TunnelItem, bool) {
	if m.Cursor < 0 || m.Cursor >= len(m.Items) {
		return TunnelItem{}, false
	}
	item, ok := m.Items[m.Cursor].(TunnelItem)
	return item, ok
}

func (m *Model) itemByID(id string) (TunnelItem, bool) {
	for _, item := range m.Items {
		if ti, ok := item.(TunnelItem); ok && ti.Tunnel.ID == id {
			return ti, true
		}
	}
	return TunnelItem{}, false
}
