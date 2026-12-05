package app

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"aidomainminer/internal/config"
	"aidomainminer/internal/credentials"
	"aidomainminer/internal/logging"
	"aidomainminer/internal/miner"
	"aidomainminer/internal/store"
	"aidomainminer/internal/update"
)

type Controller struct {
	mu        sync.Mutex
	app       *application.App
	window    *application.WebviewWindow
	tray      *application.SystemTray
	trayStart *application.MenuItem
	trayPause *application.MenuItem

	Paths   config.Paths
	Config  *config.Store
	Creds   *credentials.Manager
	DB      *store.DB
	Engine  *miner.Engine
	Hub     *eventHub
	Update  *update.Manager
	Version string

	silent      bool
	started     bool
	pendingShow bool
	quitting    bool
	allowClose  bool
	sleepTimer  *time.Timer
	boundsTimer *time.Timer
	cleanupOnce sync.Once
}

func NewController(version string) (*Controller, error) {
	paths, err := config.DefaultPaths()
	if err != nil {
		return nil, err
	}
	_ = logging.Init(paths.LogDir)
	logging.Infof("app controller init version=%s", version)
	cfgStore, err := config.NewStore(paths)
	if err != nil {
		logging.Errorf("load settings failed: %v", err)
		return nil, err
	}
	settings := cfgStore.Get()
	db, err := store.Open(settings.DatabasePath)
	if err != nil {
		return nil, err
	}
	c := &Controller{
		Paths: paths, Config: cfgStore, Creds: credentials.NewManager(),
		DB: db, Version: version,
		silent: hasArg("--silent") || hasArg("--silent-startup"),
	}
	c.Hub = newEventHub(db)
	c.Hub.onState = c.onMinerState
	c.Engine = miner.NewEngine(db, cfgStore, c.buildProviders, c.Hub.Publish)
	c.Engine.Init(context.Background())
	c.Hub.Start()
	return c, nil
}

func hasArg(target string) bool {
	for _, arg := range os.Args[1:] {
		if strings.EqualFold(strings.TrimSpace(arg), target) {
			return true
		}
	}
	return false
}

func (c *Controller) Attach(app *application.App) {
	startup := c.Config.Get().StartupWindow
	c.mu.Lock()
	c.app = app
	c.silent = c.silent || hasArg("--silent") || hasArg("--silent-startup")
	c.pendingShow = !c.silent && startup != config.StartupTray
	c.mu.Unlock()
	c.Hub.SetApp(app)
	c.setupTray()
	c.Update, _ = update.NewManager(app, c.Version, c.Config.Get().AutoCheckUpdates)
	if c.Update != nil {
		c.Update.SetOnUpdateAvailable(func(status update.Status) {
			if status.LatestVersion != "" {
				c.toast("发现新版本 v"+status.LatestVersion+"，可在设置中更新", "info")
			}
		})
	}
	app.OnShutdown(c.Cleanup)
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		c.mu.Lock()
		c.started = true
		show := c.pendingShow
		c.pendingShow = false
		c.mu.Unlock()
		if show {
			if c.Config.Get().StartupWindow == config.StartupMinimized {
				c.createStartupWindow()
			} else {
				c.ShowWindow()
			}
		}
		if c.Update != nil {
			c.Update.CheckOnStartup()
		}
	})
}

func (c *Controller) ShowWindow() {
	c.mu.Lock()
	if !c.started {
		c.pendingShow = true
		c.mu.Unlock()
		return
	}
	c.stopSleepTimerLocked()
	if c.window == nil {
		c.window = c.createWindowLocked()
	}
	win := c.window
	c.mu.Unlock()
	if win == nil {
		return
	}
	win.UnMinimise()
	win.Show()
	win.Focus()
	c.Engine.WakePaused()
	c.Hub.Publish(c.Engine.Snapshot())
}

func (c *Controller) MinimiseWindow() {
	if c.Config.Get().MinimizeBehavior == config.MinimizeTray {
		c.HideToTray()
		return
	}
	c.mu.Lock()
	win := c.window
	c.mu.Unlock()
	if win != nil {
		win.Minimise()
	}
}

func (c *Controller) ToggleMaximise() {
	c.mu.Lock()
	win := c.window
	c.mu.Unlock()
	if win != nil {
		win.ToggleMaximise()
	}
}

func (c *Controller) RequestClose() {
	if c.Config.Get().CloseBehavior == config.CloseQuit {
		c.Quit()
		return
	}
	c.HideToTray()
}

func (c *Controller) HideToTray() {
	c.saveWindowBounds()
	c.mu.Lock()
	win := c.window
	if win == nil {
		c.mu.Unlock()
		return
	}
	win.Hide()
	c.stopSleepTimerLocked()
	settings := c.Config.Get()
	if settings.TrayMode == config.TrayDelayedStop && settings.SleepDuration() > 0 {
		c.sleepTimer = time.AfterFunc(settings.SleepDuration(), func() { c.SleepNow() })
	}
	c.mu.Unlock()
	if settings.TrayMode == config.TrayPause {
		c.Engine.Pause("已隐藏到系统托盘，任务暂停")
	}
	c.Hub.Publish(c.Engine.Snapshot())
}

// SleepNow pauses all work and destroys the native window/WebView while the
// lightweight tray process keeps running.
func (c *Controller) SleepNow() {
	c.mu.Lock()
	if c.quitting {
		c.mu.Unlock()
		return
	}
	win := c.window
	if win == nil || win.IsVisible() {
		c.mu.Unlock()
		return
	}
	c.allowClose = true
	c.window = nil
	c.mu.Unlock()
	c.Engine.Sleep()
	if win != nil {
		win.Close()
	}
	c.mu.Lock()
	c.allowClose = false
	c.mu.Unlock()
	c.Hub.Publish(c.Engine.Snapshot())
}

func (c *Controller) stopSleepTimerLocked() {
	if c.sleepTimer != nil {
		c.sleepTimer.Stop()
		c.sleepTimer = nil
	}
}

func (c *Controller) onWindowCloseRequested() {
	c.mu.Lock()
	allow := c.allowClose || c.quitting
	c.mu.Unlock()
	if allow {
		return
	}
	c.RequestClose()
}

func (c *Controller) Quit() {
	c.saveWindowBounds()
	c.mu.Lock()
	if c.quitting {
		c.mu.Unlock()
		return
	}
	c.quitting = true
	c.stopSleepTimerLocked()
	c.stopBoundsTimerLocked()
	app := c.app
	c.mu.Unlock()
	c.Engine.Stop()
	if app != nil {
		app.Quit()
	}
}

func (c *Controller) Cleanup() {
	c.cleanupOnce.Do(func() {
		c.mu.Lock()
		c.stopSleepTimerLocked()
		c.stopBoundsTimerLocked()
		c.mu.Unlock()
		c.saveWindowBounds()
		c.Engine.Shutdown()
		c.Hub.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := c.DB.Checkpoint(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "checkpoint:", err)
		}
		if err := c.DB.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "close database:", err)
		}
		logging.Infof("app cleanup complete")
		logging.Close()
	})
}

func (c *Controller) onMinerState(s miner.Snapshot) {
	c.updateTrayState(s)
}
