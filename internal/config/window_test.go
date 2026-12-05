package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartupWindowDefaultsToNormal(t *testing.T) {
	s := Defaults()
	if s.StartupWindow != StartupNormal {
		t.Fatalf("unexpected default startup window: %q", s.StartupWindow)
	}
	if s.WindowBounds.Valid() {
		t.Fatalf("default bounds must not be restored: %+v", s.WindowBounds)
	}
}

func TestStartupWindowNormalize(t *testing.T) {
	valid := []string{StartupNormal, StartupMaximized, StartupMinimized, StartupTray, StartupLast}
	for _, value := range valid {
		s := Defaults()
		s.StartupWindow = value
		if err := s.Normalize(); err != nil {
			t.Fatal(err)
		}
		if s.StartupWindow != value {
			t.Fatalf("startup window %q was not preserved: %q", value, s.StartupWindow)
		}
	}

	s := Defaults()
	s.StartupWindow = "unknown"
	if err := s.Normalize(); err != nil {
		t.Fatal(err)
	}
	if s.StartupWindow != StartupNormal {
		t.Fatalf("invalid startup window was not normalized: %q", s.StartupWindow)
	}
}

func TestWindowBoundsNormalize(t *testing.T) {
	s := Defaults()
	s.StartupWindow = StartupLast
	s.WindowBounds = WindowBounds{X: -1200, Y: 40, Width: 1280, Height: 800}
	if err := s.Normalize(); err != nil {
		t.Fatal(err)
	}
	if s.WindowBounds.X != -1200 || s.WindowBounds.Width != 1280 {
		t.Fatalf("valid bounds were changed: %+v", s.WindowBounds)
	}

	s.WindowBounds.Width = 0
	if err := s.Normalize(); err != nil {
		t.Fatal(err)
	}
	if s.WindowBounds != (WindowBounds{}) {
		t.Fatalf("invalid bounds were not cleared: %+v", s.WindowBounds)
	}
}

func TestStoreLoadsLegacySettingsWithoutStartupWindow(t *testing.T) {
	dir := t.TempDir()
	paths := Paths{
		ConfigDir: dir,
		Settings:  filepath.Join(dir, "settings.json"),
		DBPath:    filepath.Join(dir, "x.db"),
	}
	legacy := `{"version":2,"theme":"dark","closeBehavior":"quit","trayMode":"pause"}`
	if err := os.WriteFile(paths.Settings, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(paths)
	if err != nil {
		t.Fatal(err)
	}
	got := store.Get()
	if got.StartupWindow != StartupNormal {
		t.Fatalf("legacy settings must default to normal: %q", got.StartupWindow)
	}
	if got.Theme != ThemeDark || got.CloseBehavior != CloseQuit || got.TrayMode != TrayPause {
		t.Fatalf("legacy settings were not preserved: %+v", got)
	}
}

func TestStorePersistsStartupWindowAndBounds(t *testing.T) {
	dir := t.TempDir()
	paths := Paths{
		ConfigDir: dir,
		Settings:  filepath.Join(dir, "settings.json"),
		DBPath:    filepath.Join(dir, "x.db"),
	}
	store, err := NewStore(paths)
	if err != nil {
		t.Fatal(err)
	}
	want := WindowBounds{X: 120, Y: 80, Width: 1180, Height: 720}
	_, err = store.Update(func(s *Settings) error {
		s.StartupWindow = StartupLast
		s.WindowBounds = want
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewStore(paths)
	if err != nil {
		t.Fatal(err)
	}
	got := reloaded.Get()
	if got.StartupWindow != StartupLast || got.WindowBounds != want {
		t.Fatalf("startup window was not persisted: %+v", got)
	}
}
