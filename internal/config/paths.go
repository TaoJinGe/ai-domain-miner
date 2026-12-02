package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Paths holds the fixed on-disk locations used by the desktop application.
type Paths struct {
	ConfigDir string
	DataDir   string
	BackupDir string
	LogDir    string
	DBPath    string
	Settings  string
}

func DefaultPaths() (Paths, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, fmt.Errorf("无法定位用户配置目录: %w", err)
	}
	root := filepath.Join(base, "AIDomainMiner")
	p := Paths{
		ConfigDir: root,
		DataDir:   filepath.Join(root, "data"),
		BackupDir: filepath.Join(root, "backups"),
		LogDir:    filepath.Join(root, "logs"),
		DBPath:    filepath.Join(root, "data", "domains.db"),
		Settings:  filepath.Join(root, "settings.json"),
	}
	for _, dir := range []string{p.ConfigDir, p.DataDir, p.BackupDir, p.LogDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return Paths{}, fmt.Errorf("创建目录 %s 失败: %w", dir, err)
		}
	}
	return p, nil
}
