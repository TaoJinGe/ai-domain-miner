package backup

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"aidomainminer/internal/config"
)

func writeArchive(dest, snapshot string, manifest Manifest, cfg config.Settings) error {
	f, err := os.CreateTemp(filepath.Dir(dest), ".backup-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	zw := zip.NewWriter(f)
	add := func(name string, data []byte) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	manifestData, _ := json.MarshalIndent(manifest, "", "  ")
	if err := add("manifest.json", manifestData); err != nil {
		return err
	}
	settingsData, _ := json.MarshalIndent(settingsFile{Settings: cfg}, "", "  ")
	if err := add("settings.json", settingsData); err != nil {
		return err
	}
	w, err := zw.Create("db.sqlite")
	if err != nil {
		return err
	}
	src, err := os.Open(snapshot)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, src); err != nil {
		src.Close()
		return err
	}
	src.Close()
	if err := zw.Close(); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

func extractDB(archive, expectedHash string) (string, error) {
	if strings.TrimSpace(expectedHash) == "" {
		return "", errors.New("备份清单缺少数据库校验值")
	}
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != "db.sqlite" {
			continue
		}
		dir, err := os.MkdirTemp("", "aidm-inspect-*")
		if err != nil {
			return "", err
		}
		path, err := extractEntry(f, dir)
		if err != nil {
			os.RemoveAll(dir)
			return "", err
		}
		hash, _, err := hashFile(path)
		if err != nil {
			os.RemoveAll(dir)
			return "", err
		}
		if !strings.EqualFold(hash, expectedHash) {
			os.RemoveAll(dir)
			return "", errors.New("备份数据库校验失败，文件可能已损坏")
		}
		return path, nil
	}
	return "", errors.New("备份缺少数据库文件")
}

func extractEntry(f *zip.File, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	rc, err := f.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()
	path := filepath.Join(dir, "restored.db")
	out, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, io.LimitReader(rc, maxDBBytes+1)); err != nil {
		out.Close()
		return "", err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	stat, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if stat.Size() > maxDBBytes {
		return "", fmt.Errorf("备份数据库超过大小限制")
	}
	return path, nil
}

func hashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}
