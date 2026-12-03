package config

import (
	"path/filepath"
	"testing"
)

func TestNormalizeMigratesRetiredMiniMaxModel(t *testing.T) {
	s := Defaults()
	s.AI.BaseURL = "https://api.minimaxi.com/v1"
	s.AI.Model = "MiniMax-M2.7"
	s.AI.GenerateModel = "MiniMax-M2.5"
	s.AI.ScoreModel = "MiniMax-M2.7-highspeed"
	if err := s.Normalize(); err != nil {
		t.Fatal(err)
	}
	if s.AI.Model != "MiniMax-M3.1-Flash" {
		t.Fatalf("retired model was not migrated: %q", s.AI.Model)
	}
	if s.AI.GenerateModel != "" || s.AI.ScoreModel != "" {
		t.Fatalf("retired overrides were not cleared: %+v", s.AI)
	}
}

func TestNormalizeUsesProviderDefaultWhenModelBlank(t *testing.T) {
	s := Defaults()
	s.AI.BaseURL = "https://api.minimaxi.com/v1"
	s.AI.Model = ""
	if err := s.Normalize(); err != nil {
		t.Fatal(err)
	}
	if s.AI.Model != "MiniMax-M3.1-Flash" {
		t.Fatalf("unexpected provider default: %q", s.AI.Model)
	}
}

func TestNormalizeSettings(t *testing.T) {
	s := Defaults()
	s.Theme = "weird"
	s.CloseBehavior = "x"
	s.TraySleepMinutes = 7
	s.Aliyun.QPS = 0
	s.Aliyun.Concurrency = 99
	s.AI.Suffixes = []string{"COM", " .io ", "bad/suffix"}
	s.AI.MinPrefixLen = 20
	s.AI.MaxPrefixLen = 5
	s.AI.GeneratePerRound = 1
	if err := s.Normalize(); err != nil {
		t.Fatal(err)
	}
	if s.Theme != ThemeSystem || s.CloseBehavior != CloseToTray || s.TraySleepMinutes != 5 {
		t.Fatalf("enum/default normalization failed: %+v", s)
	}
	if s.Aliyun.QPS < 0.2 || s.Aliyun.Concurrency != 32 {
		t.Fatalf("aliyun clamp failed: %+v", s.Aliyun)
	}
	if len(s.AI.Suffixes) != 2 || s.AI.Suffixes[0] != ".com" || s.AI.Suffixes[1] != ".io" {
		t.Fatalf("suffix normalization failed: %#v", s.AI.Suffixes)
	}
	if s.AI.MinPrefixLen != 20 || s.AI.MaxPrefixLen != 20 {
		t.Fatalf("length clamp failed: %+v", s.AI)
	}
	if s.AI.GeneratePerRound != 10 {
		t.Fatalf("generate clamp failed: %d", s.AI.GeneratePerRound)
	}
}

func TestUpdateCheckSettingMigration(t *testing.T) {
	old := Defaults()
	old.Version = 1
	old.AutoCheckUpdates = false
	if err := old.Normalize(); err != nil {
		t.Fatal(err)
	}
	if old.Version != 2 || !old.AutoCheckUpdates {
		t.Fatalf("v1 settings should opt into update checks: %+v", old)
	}

	current := Defaults()
	current.AutoCheckUpdates = false
	if err := current.Normalize(); err != nil {
		t.Fatal(err)
	}
	if current.AutoCheckUpdates {
		t.Fatal("v2 explicit false must be preserved")
	}
}

func TestStorePersists(t *testing.T) {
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
	_, err = store.Update(func(s *Settings) error {
		s.Theme = ThemeDark
		s.AI.GeneratePerRound = 123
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
	if got.Theme != ThemeDark || got.AI.GeneratePerRound != 123 {
		t.Fatalf("reload failed: %+v", got)
	}
	if got.Aliyun.AccessSecret != "" {
		t.Fatalf("secret must never be persisted")
	}
}
