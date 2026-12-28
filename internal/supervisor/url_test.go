package supervisor

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/sthbryan/ftm/internal/core"
)

func TestRepeatedURLInLogsNotifiesOnce(t *testing.T) {
	script := `echo "https://example.trycloudflare.com"
echo "https://example.trycloudflare.com"
echo "https://example.trycloudflare.com"
sleep 1`

	m, updates := newScriptManager(t, script)
	t.Cleanup(m.StopAll)

	var online int32
	m.SetNotificationHandler(func(status core.TunnelStatus) {
		if status.State == core.TunnelStateOnline {
			atomic.AddInt32(&online, 1)
		}
	})

	if err := m.Start(tunnelFixture()); err != nil {
		t.Fatalf("Start: %v", err)
	}

	waitForState(t, updates, core.TunnelStateOnline)
	time.Sleep(500 * time.Millisecond)

	if got := atomic.LoadInt32(&online); got != 1 {
		t.Errorf("every request line notified: got %d online notifications, want 1", got)
	}
}

func TestFirstURLOfARunWins(t *testing.T) {
	script := `echo "https://kolfa-1-2-3-4.run.pinggy-free.link"
sleep 0.3
echo "https://uqehf-1-2-3-4.free.pinggy.net"
sleep 1`

	m, updates := newScriptManager(t, script)
	t.Cleanup(m.StopAll)

	seen := make(chan string, 8)
	m.SetNotificationHandler(func(status core.TunnelStatus) {
		if status.State == core.TunnelStateOnline {
			seen <- status.PublicURL
		}
	})

	if err := m.Start(tunnelFixture()); err != nil {
		t.Fatalf("Start: %v", err)
	}

	waitForState(t, updates, core.TunnelStateOnline)

	select {
	case got := <-seen:
		if got != "https://kolfa-1-2-3-4.run.pinggy-free.link" {
			t.Fatalf("notified with %q, want the first URL of the run", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("never notified")
	}

	select {
	case got := <-seen:
		t.Errorf("alternate host re-notified with %q", got)
	case <-time.After(700 * time.Millisecond):
	}
}

// localhost.run gives an open link another address, and the old one dies.
func TestLocalhostRunTakesTheNewAddress(t *testing.T) {
	m, updates := newScriptManager(t, "")
	m.providers[core.ProviderLocalhostRun] = scriptProvider{script: `echo "https://one.lhr.life"
sleep 0.3
echo "https://two.lhr.life"
echo "https://two.lhr.life"
sleep 5`}
	t.Cleanup(m.StopAll)

	seen := make(chan core.TunnelStatus, 8)
	m.SetNotificationHandler(func(status core.TunnelStatus) { seen <- status })

	tunnel := tunnelFixture()
	tunnel.Provider = core.ProviderLocalhostRun
	if err := m.Start(tunnel); err != nil {
		t.Fatalf("Start: %v", err)
	}
	waitForState(t, updates, core.TunnelStateOnline)

	deadline := time.After(5 * time.Second)
	for moved := false; !moved; {
		select {
		case got := <-seen:
			moved = got.Moved
			if moved && got.PublicURL != "https://two.lhr.life" {
				t.Fatalf("moved to %q", got.PublicURL)
			}
		case <-deadline:
			t.Fatal("never said the address changed")
		}
	}

	status, _ := m.GetStatus(tunnel.ID)
	if status.PublicURL != "https://two.lhr.life" || status.Moved {
		t.Errorf("status after the change: %q, moved %v", status.PublicURL, status.Moved)
	}
	select {
	case got := <-seen:
		t.Errorf("the same address notified again: %+v", got)
	case <-time.After(300 * time.Millisecond):
	}
}

// A link that closes by itself is a drop, even when the provider exits cleanly.
func TestALinkThatClosesByItselfIsADrop(t *testing.T) {
	for _, exit := range []string{"exit 0", "exit 1"} {
		m, _ := newScriptManager(t, "echo https://one.example\nsleep 0.3\n"+exit)
		seen := make(chan core.TunnelStatus, 8)
		m.SetNotificationHandler(func(status core.TunnelStatus) { seen <- status })
		if err := m.Start(tunnelFixture()); err != nil {
			t.Fatalf("Start: %v", err)
		}

		deadline := time.After(5 * time.Second)
		for dropped := false; !dropped; {
			select {
			case got := <-seen:
				dropped = got.Dropped
			case <-deadline:
				t.Fatalf("%s: never said the link dropped", exit)
			}
		}
	}
}
