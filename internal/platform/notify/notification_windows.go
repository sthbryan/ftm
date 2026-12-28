//go:build windows

package notify

import (
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	shell32               = windows.NewLazySystemDLL("shell32.dll")
	procSetAppUserModelID = shell32.NewProc("SetCurrentProcessExplicitAppUserModelID")
)

func init() {
	id, err := windows.UTF16PtrFromString(appUserModelID)
	if err != nil {
		return
	}

	// Best effort: without it the toast still fires, it is just attributed to
	// the host process instead of the app.
	_, _, _ = procSetAppUserModelID.Call(uintptr(unsafe.Pointer(id)))
}

// runPowerShell runs a script without flashing a console window. Every
// notification used to open one.
// createNoWindow is CREATE_NO_WINDOW: powershell gets no console at all, so
// nothing can flash before -WindowStyle Hidden applies.
const createNoWindow = 0x08000000

func runPowerShell(script string) error {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	return cmd.Run()
}

type windowsNotifier struct{}

func newWindowsNotifier() Notifier {
	return &windowsNotifier{}
}

func (n *windowsNotifier) IsAvailable() bool {
	return true
}

func (n *windowsNotifier) Notify(title, body string) error {
	return runPowerShell(toastScript(title, body))
}

type windowsSoundPlayer struct{}

func newWindowsSoundPlayer() SoundPlayer {
	return &windowsSoundPlayer{}
}

func (s *windowsSoundPlayer) IsAvailable() bool {
	return true
}

func (s *windowsSoundPlayer) PlaySound(t SoundType) error {
	return runPowerShell(soundScript(t))
}
