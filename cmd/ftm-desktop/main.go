// Command ftm-desktop is the Wails window around the ftm dashboard. It owns
// the application core (or attaches to the process that does), never opens a
// terminal, and runs once per user: a second launch focuses this window.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"

	"github.com/sthbryan/ftm/internal/buildinfo"
	"github.com/sthbryan/ftm/internal/platform/autostart"
	"github.com/sthbryan/ftm/internal/platform/instance"
	"github.com/sthbryan/ftm/internal/version"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// desktopID names the window's single-instance lock. It matches the Windows
// AppUserModelID and the MSIX identity so the OS treats them as one app.
const desktopID = "com.justcallmebryan.ftm"

const mainWindowName = "ftm-main"

func main() {
	var port int
	flag.IntVar(&port, "port", 0, "Web server port")
	flag.Parse()

	// Autostart and the updater read this, so it runs before either.
	buildinfo.MarkDesktop()

	if err := autostart.New().Repair(); err != nil {
		log.Printf("Could not refresh the autostart entry: %v", err)
	}

	var ftm *appCore
	var webURL string
	leave := &leaving{}

	// application.New exits a second launch after handing over to this one,
	// before it can take the core lock or open a window.
	wailsApp := application.New(application.Options{
		Name:        "Foundry Tunnel Manager",
		Description: "Share your Foundry VTT world with your players",
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: desktopID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				application.InvokeAsync(func() { showMainWindow(webURL, ftm, leave) })
			},
		},
		ShouldQuit: leave.allowed,
		OnShutdown: func() {
			if ftm != nil {
				ftm.shutdown()
			}
		},
	})

	var err error
	webURL, ftm, err = openCore(port)
	if err != nil {
		log.Printf("Error: %v", err)
		os.Exit(1)
	}
	// Tables another ftm holds stay open when this window goes.
	if ftm != nil {
		leave.players = ftm.players
	}
	leave.ask = func(players int) { askToQuit(players, leave.confirm) }

	if ftm != nil {
		ftm.web.SetPiPOpener(func(tunnelID string) error {
			application.InvokeAsync(func() {
				openPiPWindow(wailsApp, webURL, tunnelID, leave)
			})
			return nil
		})
	}

	showMainWindow(webURL, ftm, leave)
	wailsApp.RegisterService(application.NewService(&firstPaint{app: wailsApp}))

	if err := wailsApp.Run(); err != nil {
		log.Printf("Error running Wails: %v", err)
		os.Exit(1)
	}
}

// openCore starts the core, or returns the dashboard of the ftm process
// (TUI or `ftm serve`) that already owns it, with a nil core.
func openCore(port int) (string, *appCore, error) {
	c, err := startCore(port)
	var running *instance.RunningError
	switch {
	case errors.As(err, &running):
		if running.Info == nil {
			return "", nil, running
		}
		log.Printf("Attaching to the running instance at %s", running.Info.URL())
		return running.Info.URL(), nil, nil
	case err != nil:
		return "", nil, err
	}

	log.Printf("Foundry Tunnel Manager v%s at %s", version.Version, c.url())
	return c.url(), c, nil
}

// showMainWindow opens the window, or brings it back when ftm-desktop is
// launched again from the Start menu, autostart or a shortcut. It can be gone
// while the floating window keeps ftm running.
func showMainWindow(webURL string, ftm *appCore, leave *leaving) {
	app := application.Get()
	if app == nil || webURL == "" {
		return
	}
	if win, ok := app.Window.GetByName(mainWindowName); ok {
		raise(win)
		return
	}

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             mainWindowName,
		Title:            "Foundry Tunnel Manager",
		Width:            1200,
		Height:           800,
		MinWidth:         900,
		MinHeight:        620,
		URL:              webURL,
		BackgroundColour: pageColour(app.Env.IsDarkMode()),
		DevToolsEnabled:  false,
		Mac: application.MacWindow{
			TitleBar: application.MacTitleBarHiddenInsetUnified,
		},
	})
	leave.guard(win)

	if ftm == nil {
		return
	}
	watch := func(watched bool) func(*application.WindowEvent) {
		return func(*application.WindowEvent) { ftm.watched.Store(watched) }
	}
	win.OnWindowEvent(events.Common.WindowFocus, watch(true))
	win.OnWindowEvent(events.Common.WindowLostFocus, watch(false))
	win.OnWindowEvent(events.Common.WindowMinimise, watch(false))
	win.OnWindowEvent(events.Common.WindowClosing, watch(false))
}

// firstPaint gives the first window its colour. Wails can't tell a dark system
// before it runs, and it starts services just ahead of the windows.
type firstPaint struct{ app *application.App }

func (f *firstPaint) ServiceStartup(context.Context, application.ServiceOptions) error {
	if win, ok := f.app.Window.GetByName(mainWindowName); ok {
		win.SetBackgroundColour(pageColour(f.app.Env.IsDarkMode()))
	}
	return nil
}

// pageColour is what the window shows until the page is drawn. It matches the
// default theme, so a dark one doesn't open with a white flash.
func pageColour(dark bool) application.RGBA {
	if dark {
		return application.NewRGB(16, 15, 15)
	}
	return application.NewRGB(255, 252, 240)
}

// window is the part of a Wails window raise needs.
type window interface {
	Restore()
	Show() application.Window
	Focus()
}

func raise(win window) {
	win.Restore()
	win.Show()
	win.Focus()
}
