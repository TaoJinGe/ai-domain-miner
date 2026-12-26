package config

const (
	StartupNormal    = "normal"
	StartupMaximized = "maximized"
	StartupMinimized = "minimized"
	StartupTray      = "tray"
	StartupLast      = "last"
)

// WindowBounds is the last normal window placement in DIP coordinates.
type WindowBounds struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Valid reports whether the bounds describe a restorable window. Width and
// height are bounded to avoid restoring a degenerate or absurd window.
func (b WindowBounds) Valid() bool {
	return b.X >= -50000 && b.X <= 50000 &&
		b.Y >= -50000 && b.Y <= 50000 &&
		b.Width >= 400 && b.Width <= 10000 &&
		b.Height >= 300 && b.Height <= 10000
}

func (s *Settings) normalizeStartupWindow() {
	switch s.StartupWindow {
	case StartupNormal, StartupMaximized, StartupMinimized, StartupTray, StartupLast:
	default:
		s.StartupWindow = StartupNormal
	}
	if !s.WindowBounds.Valid() {
		s.WindowBounds = WindowBounds{}
	}
}
