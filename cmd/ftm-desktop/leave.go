package main

import (
	"runtime"
	"sync/atomic"

	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// leaving decides whether ftm may quit. Quitting closes every table, so it
// asks first while there are players in.
type leaving struct {
	players func() int
	ask     func(players int)

	confirmed atomic.Bool
}

// allowed is whether ftm can quit now. When it can't, it has asked.
func (l *leaving) allowed() bool {
	if l.confirmed.Load() || l.players == nil {
		return true
	}
	players := l.players()
	if players == 0 {
		return true
	}
	l.ask(players)
	return false
}

func (l *leaving) confirm() {
	l.confirmed.Store(true)
	application.Get().Quit()
}

// guard keeps the last window open until quitting is allowed.
func (l *leaving) guard(win application.Window) {
	win.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if len(application.Get().Window.GetAll()) > 1 {
			return
		}
		if !l.allowed() {
			event.Cancel()
		}
	})
}

var asking atomic.Bool

// askToQuit shows the question without holding up the caller, which is the
// main thread when the OS wants to quit.
func askToQuit(players int, quit func()) {
	if !asking.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer asking.Store(false)

		who := i18n.T("players_in_one")
		if players > 1 {
			who = i18n.TF("players_in", players)
		}
		yes, no := i18n.T("quit"), i18n.T("cancel")
		if runtime.GOOS == "windows" {
			// The only labels a Windows message box answers to.
			yes, no = "Yes", "No"
		}

		dialog := application.Get().Dialog.Question().
			SetTitle(i18n.T("quit_title")).
			SetMessage(who + " " + i18n.T("quit_body"))
		dialog.AddButton(yes).OnClick(func() { go quit() })
		stay := dialog.AddButton(no)
		dialog.SetDefaultButton(stay).SetCancelButton(stay)
		dialog.Show()
	}()
}
