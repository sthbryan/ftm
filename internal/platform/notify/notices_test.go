package notify

import (
	"sync"
	"testing"
	"time"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/i18n"
)

type recorder struct {
	mu     sync.Mutex
	titles chan string
	sounds int
}

func (r *recorder) IsAvailable() bool { return true }
func (r *recorder) Notify(title, _ string) error {
	r.titles <- title
	return nil
}
func (r *recorder) PlaySound(SoundType) error {
	r.mu.Lock()
	r.sounds++
	r.mu.Unlock()
	return nil
}

func TestADropIsNotATableThatDidNotOpen(t *testing.T) {
	if err := i18n.Load(); err != nil {
		t.Fatal(err)
	}
	i18n.UseLanguage(i18n.LangES)
	t.Cleanup(func() { i18n.UseLanguage(i18n.LangEN) })

	r := &recorder{titles: make(chan string, 1)}
	prevNotifier, prevSound, prevAvailable := notifier, soundPlayer, available
	notifier, soundPlayer, available = r, r, true
	SetNotificationsEnabled(true)
	SetSoundEnabled(true)
	LeaveSoundsToPage(func() bool { return true })
	t.Cleanup(func() {
		notifier, soundPlayer, available = prevNotifier, prevSound, prevAvailable
		LeaveSoundsToPage(nil)
	})

	for dropped, want := range map[bool]string{true: "Se cayó el enlace", false: "No se abrió"} {
		NotifyTunnel(core.TunnelStatus{Name: "Strahd", State: core.TunnelStateError, Dropped: dropped})
		select {
		case got := <-r.titles:
			if got != want {
				t.Errorf("dropped %v: %q, want %q", dropped, got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("no notice")
		}
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sounds != 0 {
		t.Errorf("%d sounds on top of the page's", r.sounds)
	}
}
