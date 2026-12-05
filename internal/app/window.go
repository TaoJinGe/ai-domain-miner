package app

import (
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"aidomainminer/internal/config"
)

func (c *Controller) createWindowLocked() *application.WebviewWindow {
	if c.app == nil {
		return nil
	}
	settings := c.Config.Get()
	width, height := c.defaultWindowSize()
	minWidth, minHeight := 900, 560
	if width < minWidth {
		minWidth = width
	}
	if height < minHeight {
		minHeight = height
	}
	options := application.WebviewWindowOptions{
		Name: "main", Title: "AI 域名挖掘器",
		Width:                      width,
		Height:                     height,
		MinWidth:                   minWidth,
		MinHeight:                  minHeight,
		Frameless:                  runtime.GOOS == "windows",
		BackgroundColour:           application.NewRGB(247, 248, 251),
		URL:                        "/",
		DefaultContextMenuDisabled: true,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 38,
			TitleBar:                application.MacTitleBarHiddenInset,
			Backdrop:                application.MacBackdropNormal,
		},
		Windows: application.WindowsWindow{
			Theme:       application.SystemDefault,
			DisableMenu: true,
		},
	}
	switch settings.StartupWindow {
	case config.StartupMaximized:
		options.StartState = application.WindowStateMaximised
	case config.StartupMinimized:
		options.StartState = application.WindowStateMinimised
	}
	if settings.StartupWindow == config.StartupLast {
		if bounds, ok := c.restoreWindowBounds(settings.WindowBounds, minWidth, minHeight); ok {
			options.Width = bounds.Width
			options.Height = bounds.Height
			options.InitialPosition = application.WindowXY
			options.X = bounds.X
			options.Y = bounds.Y
		}
	}
	win := c.app.Window.NewWithOptions(options)
	if win == nil {
		return nil
	}
	win.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		c.mu.Lock()
		allow := c.allowClose || c.quitting
		c.mu.Unlock()
		if allow {
			return
		}
		event.Cancel()
		go c.onWindowCloseRequested()
	})
	win.OnWindowEvent(events.Common.WindowMinimise, func(*application.WindowEvent) {
		if c.Config.Get().MinimizeBehavior == config.MinimizeTray {
			go c.HideToTray()
		}
	})
	c.trackWindowBounds(win)
	return win
}

// createStartupWindow creates the first window without showing/focusing it, so
// WindowStateMinimised is preserved on startup.
func (c *Controller) createStartupWindow() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.window == nil {
		c.window = c.createWindowLocked()
	}
}

func (c *Controller) defaultWindowSize() (int, int) {
	width, height := 1120, 640
	if screen := c.app.Screen.GetPrimary(); screen != nil {
		scale := float64(screen.ScaleFactor)
		if scale <= 0 {
			scale = 1
		}
		availW := int(float64(screen.PhysicalWorkArea.Width) / scale)
		availH := int(float64(screen.PhysicalWorkArea.Height) / scale)
		if availW > 0 && availW-64 < width {
			width = availW - 64
		}
		if availH > 0 && availH-64 < height {
			height = availH - 64
		}
	}
	if width < 900 {
		width = 900
	}
	if height < 560 {
		height = 560
	}
	return width, height
}
