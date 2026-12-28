package updater

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/sthbryan/ftm/internal/buildinfo"
	"github.com/sthbryan/ftm/internal/i18n"
)

type Method string

const (
	MethodSelf     Method = "self"
	MethodStore    Method = "store"
	MethodHomebrew Method = "homebrew"
	MethodDownload Method = "download"
)

// The two packages in the tap: the desktop app and the terminal version.
const (
	brewCask    = "ftm"
	brewFormula = "ftm-cli"
)

// brewCommand refreshes the tap first: brew can go a day without doing it, and
// would say there is nothing new.
func brewCommand(desktop bool) string {
	if desktop {
		return "brew update && brew upgrade --cask " + brewCask
	}
	return "brew update && brew upgrade " + brewFormula
}

var ErrNotSelfUpdatable = errors.New("this installation cannot replace its own binary")

func Relaunch() error {
	execPath, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(execPath); err == nil {
		execPath = resolved
	}

	return relaunch(execPath)
}

// Hint says how to get the update when ftm can't install it.
func (i *Info) Hint() string {
	switch i.Method {
	case MethodStore:
		return i18n.T("update_manual_store")
	case MethodHomebrew:
		return i18n.TF("update_manual_homebrew", i.Command)
	default:
		return i18n.T("update_manual_download")
	}
}

func DetectMethod() Method {
	execPath, err := os.Executable()
	if err != nil {
		return MethodDownload
	}
	if resolved, err := filepath.EvalSymlinks(execPath); err == nil {
		execPath = resolved
	}

	method := methodFor(execPath, runtime.GOOS, buildinfo.IsDesktop())
	if method == MethodDownload && runtime.GOOS == "darwin" && caskInstalled(execPath, caskrooms()) {
		return MethodHomebrew
	}
	return method
}

func caskrooms() []string {
	rooms := []string{"/opt/homebrew/Caskroom", "/usr/local/Caskroom"}
	if prefix := os.Getenv("HOMEBREW_PREFIX"); prefix != "" {
		rooms = append(rooms, filepath.Join(prefix, "Caskroom"))
	}
	return rooms
}

// caskInstalled is whether Homebrew put this app where it is. It moves the
// bundle to Applications, so the path says nothing: what it leaves is its
// record of the cask. A second copy opened from Downloads isn't brew's.
func caskInstalled(execPath string, rooms []string) bool {
	if !strings.Contains(execPath, "/Applications/") {
		return false
	}
	return slices.ContainsFunc(rooms, func(room string) bool {
		info, err := os.Stat(filepath.Join(room, brewCask))
		return err == nil && info.IsDir()
	})
}

func methodFor(execPath, goos string, desktop bool) Method {
	path := strings.ToLower(strings.ReplaceAll(execPath, `\`, "/"))

	if goos == "windows" && strings.Contains(path, "/windowsapps/") {
		return MethodStore
	}

	if strings.Contains(path, "/cellar/") || strings.Contains(path, "/homebrew/") {
		return MethodHomebrew
	}

	if desktop || strings.Contains(path, ".app/contents/macos/") {
		return MethodDownload
	}

	return MethodSelf
}
