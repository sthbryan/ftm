//go:build windows

package notify

import (
	"encoding/xml"
	"strings"

	"git.sr.ht/~jackmordaunt/go-toast/v2/wintoast"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// appID is what Windows files ftm's notices under. It matches the identity in
// cmd/ftm-desktop/winres/winres.json.
const appID = "com.justcallmebryan.ftm"

type windowsNotifier struct{}

func newWindowsNotifier() Notifier {
	return &windowsNotifier{}
}

func (n *windowsNotifier) IsAvailable() bool {
	return true
}

// Notify talks to Windows directly. PowerShell can show a notice too, but it
// hangs when a program without a console starts it, as the desktop app does.
func (n *windowsNotifier) Notify(title, body string) error {
	if err := register(); err != nil {
		return err
	}
	return wintoast.Push(appID, toastXML(title, body))
}

// register tells Windows ftm's name. It drops notices from an app it doesn't
// know, without an error.
func register() error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\AppUserModelId\`+appID, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue("DisplayName", "Foundry Tunnel Manager")
}

// toastXML is silent because ftm plays its own sound, when sounds are on.
func toastXML(title, body string) string {
	return `<toast><visual><binding template="ToastGeneric"><text>` + escape(title) + `</text><text>` + escape(body) +
		`</text></binding></visual><audio silent="true"/></toast>`
}

func escape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

type windowsSoundPlayer struct{}

func newWindowsSoundPlayer() SoundPlayer {
	return &windowsSoundPlayer{}
}

func (s *windowsSoundPlayer) IsAvailable() bool {
	return true
}

var messageBeep = windows.NewLazySystemDLL("user32.dll").NewProc("MessageBeep")

// PlaySound plays one of the sounds the user has chosen in Windows.
func (s *windowsSoundPlayer) PlaySound(t SoundType) error {
	const (
		hand        = 0x10
		exclamation = 0x30
		asterisk    = 0x40
	)
	sound := uintptr(asterisk)
	switch t {
	case SoundError:
		sound = hand
	case SoundWarning, SoundAlert:
		sound = exclamation
	}
	if ok, _, err := messageBeep.Call(sound); ok == 0 {
		return err
	}
	return nil
}
