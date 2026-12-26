package app

import (
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"aidomainminer/internal/config"
	"aidomainminer/internal/logging"
)

const windowBoundsSaveDelay = 450 * time.Millisecond

// trackWindowBounds records the last normal window placement for "last" mode.
func (c *Controller) trackWindowBounds(win *application.WebviewWindow) {
	schedule := func(*application.WindowEvent) { c.scheduleWindowBoundsSave() }
	win.OnWindowEvent(events.Common.WindowDidMove, schedule)
	win.OnWindowEvent(events.Common.WindowDidResize, schedule)
}

func (c *Controller) scheduleWindowBoundsSave() {
	if c.Config.Get().StartupWindow != config.StartupLast {
		return
	}
	c.mu.Lock()
	if c.boundsTimer != nil {
		c.boundsTimer.Stop()
	}
	c.boundsTimer = time.AfterFunc(windowBoundsSaveDelay, c.saveWindowBounds)
	c.mu.Unlock()
}

func (c *Controller) stopBoundsTimerLocked() {
	if c.boundsTimer != nil {
		c.boundsTimer.Stop()
		c.boundsTimer = nil
	}
}

// saveWindowBounds persists the current normal placement for the "last" mode.
func (c *Controller) saveWindowBounds() {
	if c.Config.Get().StartupWindow != config.StartupLast {
		return
	}
	bounds, ok := c.currentWindowBounds()
	if !ok || c.Config.Get().WindowBounds == bounds {
		return
	}
	if _, err := c.Config.Update(func(settings *config.Settings) error {
		settings.WindowBounds = bounds
		return nil
	}); err != nil {
		logging.Errorf("save window bounds failed: %v", err)
	}
}

func (c *Controller) currentWindowBounds() (config.WindowBounds, bool) {
	c.mu.Lock()
	win := c.window
	c.mu.Unlock()
	if win == nil || !win.IsVisible() || win.IsMinimised() || win.IsMaximised() || win.IsFullscreen() {
		return config.WindowBounds{}, false
	}
	rect := win.Bounds()
	bounds := config.WindowBounds{X: rect.X, Y: rect.Y, Width: rect.Width, Height: rect.Height}
	if !bounds.Valid() {
		return config.WindowBounds{}, false
	}
	return bounds, true
}

// mergeWindowBounds keeps stored placement when the frontend saves a settings
// draft; switching to "last" snapshots the current window instead.
func (c *Controller) mergeWindowBounds(next config.Settings) config.Settings {
	next.WindowBounds = c.Config.Get().WindowBounds
	if next.StartupWindow != config.StartupLast {
		return next
	}
	if bounds, ok := c.currentWindowBounds(); ok {
		next.WindowBounds = bounds
	}
	return next
}

// restoreWindowBounds clamps saved bounds to the nearest connected screen so a
// removed monitor cannot strand the window off-screen.
func (c *Controller) restoreWindowBounds(saved config.WindowBounds, minWidth, minHeight int) (config.WindowBounds, bool) {
	if c.app == nil || !saved.Valid() || len(c.app.Screen.GetAll()) == 0 {
		return config.WindowBounds{}, false
	}
	rect := application.Rect{X: saved.X, Y: saved.Y, Width: saved.Width, Height: saved.Height}
	screen := c.app.Screen.ScreenNearestDipRect(rect)
	if screen == nil {
		return config.WindowBounds{}, false
	}
	area := screen.WorkArea
	if area.Width <= 0 || area.Height <= 0 {
		return config.WindowBounds{}, false
	}
	width, height := saved.Width, saved.Height
	if width < minWidth {
		width = minWidth
	}
	if height < minHeight {
		height = minHeight
	}
	if width > area.Width {
		width = area.Width
	}
	if height > area.Height {
		height = area.Height
	}
	x, y := saved.X, saved.Y
	if x < area.X {
		x = area.X
	}
	if y < area.Y {
		y = area.Y
	}
	if x+width > area.X+area.Width {
		x = area.X + area.Width - width
	}
	if y+height > area.Y+area.Height {
		y = area.Y + area.Height - height
	}
	return config.WindowBounds{X: x, Y: y, Width: width, Height: height}, true
}
