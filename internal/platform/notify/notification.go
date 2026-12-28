package notify

import (
	"log"
	"sync"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/i18n"
)

type Notifier interface {
	Notify(title, body string) error
	IsAvailable() bool
}

type SoundPlayer interface {
	PlaySound(t SoundType) error
	IsAvailable() bool
}

type SoundType int

const (
	SoundStartup SoundType = iota
	SoundSuccess
	SoundError
	SoundWarning
	SoundAlert
	SoundInfo
)

func (s SoundType) String() string {
	switch s {
	case SoundStartup:
		return "startup"
	case SoundSuccess:
		return "success"
	case SoundError:
		return "error"
	case SoundWarning:
		return "warning"
	case SoundAlert:
		return "alert"
	case SoundInfo:
		return "info"
	default:
		return "unknown"
	}
}

var (
	notifier             Notifier
	soundPlayer          SoundPlayer
	available            bool
	soundEnabled         bool
	notificationsEnabled bool
	pageSounds           func() bool
	mu                   sync.RWMutex
)

func Init() {
	n, s := newPlatformNotifier()
	if n != nil && n.IsAvailable() {
		notifier = n
		soundPlayer = s
		available = true
		log.Printf("[notifications] Using platform-native")
		return
	}

	n, s = newGoNotification()
	if n != nil && n.IsAvailable() {
		notifier = n
		soundPlayer = s
		available = true
		log.Printf("[notifications] Using fallback")
		return
	}

	available = false
	log.Printf("[notifications] Running in silent mode")
}

func SetSoundEnabled(enabled bool) {
	mu.Lock()
	soundEnabled = enabled
	mu.Unlock()
}

func SetNotificationsEnabled(enabled bool) {
	mu.Lock()
	notificationsEnabled = enabled
	mu.Unlock()
}

func Notify(title, body string) error {
	mu.RLock()
	enabled := notificationsEnabled
	mu.RUnlock()

	if !enabled {
		return nil
	}

	if notifier == nil || !available {
		log.Printf("[notification] %s: %s", title, body)
		return nil
	}

	go func() {
		if err := notifier.Notify(title, body); err != nil {
			log.Printf("[notification] %s: %v", title, err)
		}
	}()

	return nil
}

func PlaySound(t SoundType) error {
	mu.RLock()
	enabled := soundEnabled
	mu.RUnlock()

	if !enabled {
		return nil
	}

	if soundPlayer == nil || !available {
		return nil
	}

	go func() {
		if err := soundPlayer.PlaySound(t); err != nil {
			log.Printf("[notification] sound: %v", err)
		}
	}()

	return nil
}

// NotifyTunnel says what happened to a table, in the words the dashboard uses.
func NotifyTunnel(status core.TunnelStatus) {
	name := status.Name
	switch {
	case status.Dropped:
		send(SoundError, i18n.T("notify_title_dropped"), i18n.TF("notify_tunnel_dropped", name))
		return
	case status.Moved:
		send(SoundWarning, i18n.T("notify_title_moved"), i18n.TF("notify_tunnel_moved", name, status.PublicURL))
		return
	}

	switch status.State {
	case core.TunnelStateOnline:
		send(SoundSuccess, i18n.T("notify_title_open"), i18n.TF("notify_tunnel_active", name, status.PublicURL))
	case core.TunnelStateError:
		send(SoundError, i18n.T("notify_title_error"), i18n.TF("notify_tunnel_error", name))
	case core.TunnelStateTimeout:
		send(SoundError, i18n.T("notify_title_error"), i18n.TF("notify_tunnel_timeout", name))
	case core.TunnelStateStopping:
		send(SoundInfo, i18n.T("notify_title_closed"), i18n.TF("notify_tunnel_stopped", name))
	}
}

func NotifyNewVisitor(name string, visitors int) {
	_ = Notify(i18n.T("notify_visitor_title"), i18n.TF("notify_visitor_body", name, visitors))
}

// NotifyExpiration warns that a link is about to close, or closed when no
// minutes are left.
func NotifyExpiration(name string, minutes int) {
	switch minutes {
	case 0:
		send(SoundError, i18n.T("tunnel_expired"), i18n.TF("notify_tunnel_expired", name))
	case 1:
		send(SoundAlert, i18n.T("tunnel_expiring"), i18n.TF("notify_tunnel_expiring_one", name))
	default:
		send(SoundWarning, i18n.T("tunnel_expiring"), i18n.TF("notify_tunnel_expiring", name, minutes))
	}
}

func send(sound SoundType, title, body string) {
	_ = Notify(title, body)
	mu.RLock()
	silent := pageSounds != nil && pageSounds()
	mu.RUnlock()
	if !silent {
		_ = PlaySound(sound)
	}
}

// LeaveSoundsToPage keeps notices silent while playing says that an open
// dashboard is making the same sound.
func LeaveSoundsToPage(playing func() bool) {
	mu.Lock()
	pageSounds = playing
	mu.Unlock()
}
