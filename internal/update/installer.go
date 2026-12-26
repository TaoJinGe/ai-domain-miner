package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// windowsInstaller reports whether the selected artifact is a setup program
// that should be launched instead of a payload the updater swaps in place.
func windowsInstaller(rel *updater.Release) bool {
	return runtime.GOOS == "windows" && rel != nil &&
		len(rel.Artifact.Filename) > 4 &&
		filepath.Ext(rel.Artifact.Filename) == ".exe"
}

// downloadInstaller streams the setup program to a temp file and authenticates
// it before anything is executed.
func (m *Manager) downloadInstaller(ctx context.Context, rel *updater.Release) error {
	dir, err := os.MkdirTemp("", "ai-domain-miner-update")
	if err != nil {
		return fmt.Errorf("创建更新临时目录失败: %w", err)
	}
	path := filepath.Join(dir, filepath.Base(rel.Artifact.Filename))
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("创建更新文件失败: %w", err)
	}
	downloadErr := m.provider.Download(ctx, rel, file, func(written, total int64) {
		m.setProgress(updater.Progress{Written: written, Total: total, Provider: m.provider.Name()})
	})
	if closeErr := file.Close(); downloadErr == nil {
		downloadErr = closeErr
	}
	if downloadErr != nil {
		_ = os.Remove(path)
		return downloadErr
	}
	m.setState(updater.StateVerifying, "")
	digest, err := fileSHA256(path)
	if err != nil {
		_ = os.Remove(path)
		return err
	}
	if rel.Verification != nil && len(rel.Verification.Digest) > 0 && !equalDigest(digest, rel.Verification.Digest) {
		_ = os.Remove(path)
		return fmt.Errorf("更新包 SHA-256 校验失败")
	}
	if rel.Verification != nil && len(rel.Verification.Signature) > 0 {
		if !ed25519.Verify(m.pubKey, digest, rel.Verification.Signature) {
			_ = os.Remove(path)
			return fmt.Errorf("更新包签名校验失败")
		}
	}
	m.mu.Lock()
	m.installerPath = path
	m.mu.Unlock()
	return nil
}

// LaunchInstaller starts the downloaded setup program and quits the app so the
// wizard can replace files without fighting the running process.
func (m *Manager) LaunchInstaller() error {
	m.mu.RLock()
	path := m.installerPath
	m.mu.RUnlock()
	if path == "" {
		return fmt.Errorf("还没有下载安装程序，请先点击立即更新")
	}
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("安装程序不存在，请重新下载")
	}
	cmd := exec.Command("cmd", "/c", "start", "", path)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动安装程序失败: %w", err)
	}
	go func() {
		time.Sleep(1200 * time.Millisecond)
		if m.app != nil {
			m.app.Quit()
		}
	}()
	return nil
}

// InstallerReady reports whether a verified installer is waiting to run.
func (m *Manager) InstallerReady() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.installerPath != ""
}

func fileSHA256(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	hasher := sha256.New()
	if _, err := file.WriteTo(hasher); err != nil {
		return nil, err
	}
	return hasher.Sum(nil), nil
}

func equalDigest(a, b []byte) bool {
	return len(a) == len(b) && hex.EncodeToString(a) == hex.EncodeToString(b)
}
