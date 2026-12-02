package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Store keeps the current settings in memory and persists them atomically.
type Store struct {
	mu      sync.RWMutex
	paths   Paths
	current Settings
}

func NewStore(paths Paths) (*Store, error) {
	s := &Store{paths: paths, current: Defaults()}
	if err := s.load(); err != nil {
		return nil, err
	}
	s.current.EnsureDatabasePath(paths.DBPath)
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.paths.Settings)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("读取设置失败: %w", err)
	}
	var loaded Settings
	if err := json.Unmarshal(data, &loaded); err != nil {
		backup := s.paths.Settings + ".broken"
		_ = os.WriteFile(backup, data, 0o600)
		return fmt.Errorf("设置文件损坏，已保留副本到 %s: %w", backup, err)
	}
	// Missing arrays are filled with safe defaults rather than becoming invalid.
	if len(loaded.AI.Suffixes) == 0 {
		loaded.AI.Suffixes = Defaults().AI.Suffixes
	}
	if err := loaded.Normalize(); err != nil {
		return err
	}
	s.current = loaded
	return nil
}

func (s *Store) Paths() Paths {
	return s.paths
}

func (s *Store) Get() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneSettings(s.current)
}

// Update applies a mutator to a copy of the current settings and persists it.
func (s *Store) Update(mutator func(*Settings) error) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := cloneSettings(s.current)
	if err := mutator(&next); err != nil {
		return s.current, err
	}
	if err := next.Validate(); err != nil {
		return s.current, err
	}
	if err := next.Normalize(); err != nil {
		return s.current, err
	}
	if err := writeJSONAtomic(s.paths.Settings, next); err != nil {
		return s.current, err
	}
	s.current = next
	return cloneSettings(next), nil
}

func (s *Store) Save(next Settings) (Settings, error) {
	return s.Update(func(dst *Settings) error {
		*dst = cloneSettings(next)
		return nil
	})
}

// SaveRaw is used by backup restore to replace non-sensitive preferences.
func (s *Store) SaveRaw(next Settings) error {
	next.Aliyun.AccessSecret = ""
	if err := next.Normalize(); err != nil {
		return err
	}
	next.EnsureDatabasePath(s.paths.DBPath)
	if err := writeJSONAtomic(s.paths.Settings, next); err != nil {
		return err
	}
	s.mu.Lock()
	s.current = cloneSettings(next)
	s.mu.Unlock()
	return nil
}

func writeJSONAtomic(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化设置失败: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".settings-*.tmp")
	if err != nil {
		return fmt.Errorf("创建设置临时文件失败: %w", err)
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("写入设置失败: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return fmt.Errorf("保存设置失败: %w", err)
	}
	return nil
}

func cloneSettings(in Settings) Settings {
	out := in
	out.AI.Suffixes = append([]string(nil), in.AI.Suffixes...)
	return out
}
