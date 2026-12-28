package tui

import (
	"context"
	"time"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/provider"
	"github.com/sthbryan/ftm/internal/ui/tui/views"
	"github.com/sthbryan/ftm/internal/updater"
)

type viewState int

const (
	viewList viewState = iota
	viewLogs
	viewNewTunnel
	viewEditTunnel
	viewConfirm
	viewSettings
	viewKeys
)

// confirmKind is what a modal asks.
type confirmKind int

const (
	confirmDeleteTunnel confirmKind = iota
	confirmClearTunnels
	confirmCloseTunnel
	confirmQuit
	confirmUpdate
	// noticeUpdate only tells how to update an ftm that cannot do it itself.
	noticeUpdate
)

type Model struct {
	App            Backend
	Keys           KeyMap
	State          viewState
	Width          int
	Height         int
	Cursor         int
	Items          []list.Item
	LogViewport    viewport.Model
	SelectedTunnel string

	EditorFocus     int
	Draft           TunnelDraft
	editingTunnelID string
	SettingsView    *views.Settings

	// Message is the last notice; problem says it is about something wrong.
	Message      string
	problem      bool
	messageUntil time.Time
	messageSeq   int
	messageTimer int

	// The modal: what it asks, about which connection, and which of its
	// buttons has the focus. The first one is always the safe one.
	pendingConfirm confirmKind
	pendingID      string
	pendingName    string
	modalFocus     int

	UpdateAvailable *updater.Info
	RelaunchOnExit  bool
	updating        bool

	// installs holds the connections waiting for their provider, and
	// downloads how far each provider is.
	installs  map[string]bool
	downloads map[core.Provider]provider.DownloadProgress

	// frame turns the spinners while something is in progress. still is a
	// terminal where nothing may move.
	frame    int
	spinning bool
	clocking bool
	still    bool

	hits   []views.Hit
	mouseX int
	mouseY int

	prefs      Prefs
	logsID     string
	logs       []string
	lost       bool
	ctx        context.Context
	events     <-chan tea.Msg
	stopEvents func()
}

type TunnelDraft struct {
	ID       string
	Name     string
	Provider string
	Port     string
}

type TunnelItem struct {
	Tunnel core.TunnelConfig
	Status core.TunnelStatus
	// Running is true while the tunnel is starting, connecting or online.
	Running bool
}

func (i TunnelItem) FilterValue() string { return i.Tunnel.Name }
