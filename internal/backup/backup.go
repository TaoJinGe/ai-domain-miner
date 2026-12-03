package backup

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"aidomainminer/internal/config"
	"aidomainminer/internal/store"
)

const (
	Format        = "ai-domain-miner-backup"
	FormatVersion = 1
	maxDBBytes    = 4 << 30
)

type Manifest struct {
	Format        string `json:"format"`
	FormatVersion int    `json:"formatVersion"`
	AppVersion    string `json:"appVersion"`
	SchemaVersion int    `json:"schemaVersion"`
	CreatedAt     string `json:"createdAt"`
	Domains       int64  `json:"domains"`
	Prompts       int64  `json:"prompts"`
	Tokens        int64  `json:"tokens"`
	DBsha256      string `json:"dbSha256"`
}

type Info struct {
	Path       string `json:"path"`
	CreatedAt  string `json:"createdAt"`
	AppVersion string `json:"appVersion"`
	Schema     int    `json:"schemaVersion"`
	Domains    int64  `json:"domains"`
	Prompts    int64  `json:"prompts"`
	Tokens     int64  `json:"tokens"`
	SizeBytes  int64  `json:"sizeBytes"`
}

type settingsFile struct {
	Settings config.Settings `json:"settings"`
}

func Create(ctx context.Context, db *store.DB, cfg config.Settings, appVersion, dest string) (Info, error) {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return Info{}, err
	}
	tmpDir, err := os.MkdirTemp("", "aidm-backup-*")
	if err != nil {
		return Info{}, err
	}
	defer os.RemoveAll(tmpDir)
	snapshot := filepath.Join(tmpDir, "db.sqlite")
	if err := db.SnapshotTo(ctx, snapshot); err != nil {
		return Info{}, err
	}
	stats, err := db.Stats(ctx)
	if err != nil {
		return Info{}, err
	}
	prompts, _ := db.CountPrompts(ctx)
	hash, _, err := hashFile(snapshot)
	if err != nil {
		return Info{}, err
	}
	manifest := Manifest{
		Format: Format, FormatVersion: FormatVersion, AppVersion: appVersion,
		SchemaVersion: store.SchemaVersion, CreatedAt: store.Now(),
		Domains: stats.Generated, Prompts: prompts, Tokens: stats.Tokens, DBsha256: hash,
	}
	if err := writeArchive(dest, snapshot, manifest, sensitiveStripped(cfg)); err != nil {
		return Info{}, err
	}
	archiveStat, err := os.Stat(dest)
	if err != nil {
		return Info{}, err
	}
	return Info{
		Path: dest, CreatedAt: manifest.CreatedAt, AppVersion: appVersion,
		Schema: store.SchemaVersion, Domains: stats.Generated, Prompts: prompts,
		Tokens: stats.Tokens, SizeBytes: archiveStat.Size(),
	}, nil
}

func sensitiveStripped(cfg config.Settings) config.Settings {
	cfg.Aliyun.AccessKeyID = ""
	cfg.Aliyun.AccessSecret = ""
	return cfg
}

func Inspect(archive string) (Info, error) {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return Info{}, fmt.Errorf("无法读取备份文件: %w", err)
	}
	defer zr.Close()
	var manifest Manifest
	var dbEntry *zip.File
	for _, f := range zr.File {
		switch f.Name {
		case "manifest.json":
			if err := readJSON(f, &manifest); err != nil {
				return Info{}, err
			}
		case "db.sqlite":
			dbEntry = f
		case "settings.json":
			// Validated when restoring; malformed settings must not hide data issues.
		default:
			return Info{}, fmt.Errorf("备份包含未知文件: %s", f.Name)
		}
	}
	if manifest.Format != Format || manifest.FormatVersion != FormatVersion {
		return Info{}, errors.New("不是受支持的 AI 域名挖掘器备份文件")
	}
	if manifest.SchemaVersion != store.SchemaVersion {
		return Info{}, fmt.Errorf("备份数据库版本 %d 与当前程序 %d 不兼容", manifest.SchemaVersion, store.SchemaVersion)
	}
	if dbEntry == nil {
		return Info{}, errors.New("备份缺少数据库文件")
	}
	if dbEntry.UncompressedSize64 > maxDBBytes {
		return Info{}, errors.New("备份数据库过大")
	}
	extracted, err := extractDB(archive, manifest.DBsha256)
	if err != nil {
		return Info{}, err
	}
	defer os.RemoveAll(filepath.Dir(extracted))
	if err := validateSQLite(extracted); err != nil {
		return Info{}, err
	}
	stat, _ := os.Stat(archive)
	return Info{
		Path: archive, CreatedAt: manifest.CreatedAt, AppVersion: manifest.AppVersion,
		Schema: manifest.SchemaVersion, Domains: manifest.Domains, Prompts: manifest.Prompts,
		Tokens: manifest.Tokens, SizeBytes: stat.Size(),
	}, nil
}

func ExtractDatabase(archive string) (string, error) {
	if _, err := Inspect(archive); err != nil {
		return "", err
	}
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	var dbEntry *zip.File
	for _, f := range zr.File {
		if f.Name == "db.sqlite" {
			dbEntry = f
			break
		}
	}
	if dbEntry == nil {
		return "", errors.New("备份缺少数据库文件")
	}
	dir, err := os.MkdirTemp("", "aidm-restore-*")
	if err != nil {
		return "", err
	}
	path, err := extractEntry(dbEntry, dir)
	if err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return path, nil
}

func ReadSettings(archive string) (*config.Settings, error) {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != "settings.json" {
			continue
		}
		var payload settingsFile
		if err := readJSON(f, &payload); err != nil {
			return nil, err
		}
		return &payload.Settings, nil
	}
	return nil, nil
}

func readJSON(f *zip.File, dst any) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	dec := json.NewDecoder(io.LimitReader(rc, 4<<20))
	return dec.Decode(dst)
}
