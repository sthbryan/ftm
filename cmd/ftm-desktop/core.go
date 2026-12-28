package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"

	"github.com/sthbryan/ftm/internal/core"
	"github.com/sthbryan/ftm/internal/events"
	"github.com/sthbryan/ftm/internal/i18n"
	"github.com/sthbryan/ftm/internal/platform/instance"
	"github.com/sthbryan/ftm/internal/platform/notify"
	"github.com/sthbryan/ftm/internal/service"
	"github.com/sthbryan/ftm/internal/store"
	"github.com/sthbryan/ftm/internal/supervisor"
	"github.com/sthbryan/ftm/internal/transport/httpapi"
)

// core is the application core this window owns: the store, the supervisor,
// the event bus, the service and the HTTP server every surface talks to.
// Only cmd/* wires these together; the desktop never goes through the TUI.
type appCore struct {
	service    *service.Service
	bus        *events.Bus
	manager    *supervisor.Manager
	web        *httpapi.Server
	expiration *notify.ExpirationMonitor

	lock         *instance.Lock
	stop         context.CancelFunc
	shutdownOnce sync.Once

	// watched is whether the window is in front of the other apps.
	watched atomic.Bool
	leaving atomic.Bool
}

// startCore takes the single-instance lock, opens the config and serves the
// dashboard. When another ftm process (the TUI or `ftm serve`) already owns
// the core it returns that process as an *instance.RunningError and the
// window attaches to it instead.
func startCore(port int) (*appCore, error) {
	if err := i18n.Load(); err != nil {
		return nil, fmt.Errorf("failed to load translations: %w", err)
	}

	dirs := store.DefaultDirs()

	lock, err := instance.Acquire(dirs.Runtime)
	if err != nil {
		return nil, err
	}

	st, err := store.Open(dirs)
	if err != nil {
		_ = lock.Release()
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	cfg := st.Snapshot()
	i18n.UseLanguage(cfg.Language)

	manager := supervisor.NewManager()
	bus := events.New()
	manager.SetEvents(bus)

	ctx, stop := context.WithCancel(context.Background())
	c := &appCore{
		service: service.New(st, manager, bus),
		bus:     bus,
		manager: manager,
		lock:    lock,
		stop:    stop,
	}

	manager.SetProviderExpiration(cfg.ProviderExpirationMinutes)
	manager.SetVisitorTracking(cfg.CountVisitors)
	c.wireNotifications(cfg)

	c.service.Run(ctx)

	if port > 0 {
		if err := c.service.SetWebPort(port); err != nil {
			log.Printf("Could not save the web port: %v", err)
		}
	}

	c.web = httpapi.NewServer(c.service, bus)
	c.web.SetToken(lock.Token())
	if err := c.web.Start(); err != nil {
		c.web = nil
		c.shutdown()
		return nil, fmt.Errorf("failed to start web server: %w", err)
	}

	if err := lock.Publish(c.web.Port()); err != nil {
		log.Printf("Could not publish the runtime file: %v", err)
	}

	return c, nil
}

// wireNotifications sends OS notifications for tunnel changes, unless the
// window is in front to show them itself.
func (c *appCore) wireNotifications(cfg core.Config) {
	notify.Init()
	notify.LeaveSoundsToPage(func() bool { return c.web != nil && c.web.ClientCount() > 0 })
	notify.SetSoundEnabled(cfg.NotificationSound)
	notify.SetNotificationsEnabled(cfg.NotificationsStatus == core.NotificationGranted)

	c.expiration = notify.NewExpirationMonitor(notify.ExpirationConfig{
		Thresholds:                cfg.ExpirationThresholds,
		ProviderExpirationMinutes: cfg.ProviderExpirationMinutes,
	}, func(name string, mins int) {
		if !c.nativeNotifications() {
			return
		}
		notify.NotifyExpiration(name, mins)
	})

	c.manager.SetNotificationHandler(func(status core.TunnelStatus) {
		if !c.nativeNotifications() {
			return
		}
		notify.NotifyTunnel(status)
	})

	c.manager.SetVisitorHandler(func(status core.TunnelStatus) {
		if c.web != nil {
			c.web.BroadcastNewVisitor(status)
		}
		if !c.nativeNotifications() {
			return
		}
		notify.NotifyNewVisitor(status.Name, status.Visitors)
	})

	c.manager.SetExpirationCallbacks(
		c.expiration.Start,
		func(id string) { c.expiration.Stop(id) },
	)
}

// nativeNotifications is whether a notice has to come from the OS. The window
// stays connected behind Foundry or minimised, where nobody sees it.
func (c *appCore) nativeNotifications() bool {
	return !c.leaving.Load() && !c.watched.Load()
}

// players is how many are in across the open tables.
func (c *appCore) players() int {
	total := 0
	for _, tunnel := range c.service.TunnelViews() {
		total += tunnel.Status.ActiveSessions
	}
	return total
}

func (c *appCore) url() string { return c.web.URL() }

func (c *appCore) shutdown() {
	c.shutdownOnce.Do(func() {
		c.leaving.Store(true)
		c.service.StopAll()
		if c.web != nil {
			if err := c.web.Stop(); err != nil {
				log.Printf("Error stopping web server: %v", err)
			}
		}
		c.stop()
		c.bus.Close()
		if c.expiration != nil {
			c.expiration.StopAll()
		}
		if err := c.lock.Release(); err != nil {
			log.Printf("Error releasing the instance lock: %v", err)
		}
	})
}
