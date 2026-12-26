package update

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

type Manager struct {
	app      *application.App
	updater  *updater.Updater
	current  string
	provider *SignedGitHubProvider
	pubKey   ed25519.PublicKey

	mu            sync.RWMutex
	state         updater.State
	release       *updater.Release
	progress      updater.Progress
	lastErr       string
	autoCheck     bool
	busy          bool
	initErr       error
	installerPath string

	onAvailable func(Status)
}

func NewManager(app *application.App, currentVersion string, autoCheck bool) (*Manager, error) {
	m := &Manager{
		app: app, current: currentVersion, autoCheck: autoCheck,
		state: updater.StateIdle,
	}
	if app == nil || app.Updater == nil {
		m.state = updater.StateError
		m.initErr = errors.New("update: application updater is unavailable")
		m.lastErr = m.initErr.Error()
		return m, m.initErr
	}
	m.updater = app.Updater
	pub, err := PublicKey()
	if err != nil {
		m.state = updater.StateError
		m.initErr = err
		m.lastErr = err.Error()
		return m, err
	}
	provider, err := NewSignedGitHubProvider(ReleaseRepository, currentVersion, pub)
	if err != nil {
		m.state = updater.StateError
		m.initErr = err
		m.lastErr = err.Error()
		return m, err
	}
	m.provider = provider
	m.pubKey = pub
	err = m.updater.Init(updater.Config{
		CurrentVersion: currentVersion,
		Providers:      []updater.Provider{provider},
		PublicKey:      pub,
		Platform:       runtime.GOOS,
		Arch:           runtime.GOARCH,
		Window:         updater.WindowNone,
	})
	if err != nil {
		m.state = updater.StateError
		m.initErr = err
		m.lastErr = err.Error()
		return m, err
	}
	m.bindEvents()
	m.emit()
	return m, nil
}

func (m *Manager) bindEvents() {
	m.app.Event.On(updater.EventCheckStarted, func(*application.CustomEvent) {
		m.setState(updater.StateChecking, "")
	})
	m.app.Event.On(updater.EventUpdateAvailable, func(event *application.CustomEvent) {
		if rel, ok := event.Data.(*updater.Release); ok {
			m.setRelease(rel, updater.StateAvailable)
		}
	})
	m.app.Event.On(updater.EventNoUpdate, func(*application.CustomEvent) {
		m.mu.Lock()
		m.release = nil
		m.state = updater.StateUpToDate
		m.lastErr = ""
		m.mu.Unlock()
		m.emit()
	})
	m.app.Event.On(updater.EventDownloadStarted, func(event *application.CustomEvent) {
		if rel, ok := event.Data.(*updater.Release); ok {
			m.mu.Lock()
			m.release = rel
			m.mu.Unlock()
		}
		m.setState(updater.StateDownloading, "")
	})
	m.app.Event.On(updater.EventDownloadProgress, func(event *application.CustomEvent) {
		switch p := event.Data.(type) {
		case updater.Progress:
			m.setProgress(p)
		case *updater.Progress:
			m.setProgress(*p)
		}
	})
	m.app.Event.On(updater.EventDownloadComplete, func(*application.CustomEvent) {
		m.setState(updater.StateVerifying, "")
	})
	m.app.Event.On(updater.EventVerifying, func(*application.CustomEvent) {
		m.setState(updater.StateVerifying, "")
	})
	m.app.Event.On(updater.EventInstalling, func(*application.CustomEvent) {
		m.setState(updater.StateInstalling, "")
	})
	m.app.Event.On(updater.EventUpdateReady, func(*application.CustomEvent) {
		m.setState(updater.StateReady, "")
	})
	m.app.Event.On(updater.EventError, func(event *application.CustomEvent) {
		if info, ok := event.Data.(updater.ErrorInfo); ok {
			m.setState(updater.StateError, info.Message)
			return
		}
		m.setState(updater.StateError, "更新失败")
	})
}

func (m *Manager) Status() Status {
	if m == nil {
		return Status{State: updater.StateUnconfigured, ReleaseURL: ReleasePageURL}
	}
	return m.snapshot()
}

func (m *Manager) Check(ctx context.Context) (Status, error) {
	if m == nil || m.initErr != nil {
		return m.Status(), m.initErr
	}
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return m.snapshot(), errors.New("正在检查或下载更新，请稍候")
	}
	m.busy = true
	m.state = updater.StateChecking
	m.lastErr = ""
	m.mu.Unlock()
	m.emit()

	rel, err := m.updater.Check(ctx)
	m.mu.Lock()
	m.busy = false
	if err != nil {
		m.state = updater.StateError
		m.lastErr = err.Error()
	} else if rel == nil {
		m.release = nil
		m.state = updater.StateUpToDate
	} else {
		m.release = rel
		m.state = updater.StateAvailable
	}
	m.mu.Unlock()
	m.emit()
	if err == nil && rel != nil && m.onAvailable != nil {
		m.onAvailable(m.snapshot())
	}
	return m.snapshot(), err
}

func (m *Manager) DownloadAndInstall(ctx context.Context) (Status, error) {
	if m == nil || m.initErr != nil {
		return m.Status(), m.initErr
	}
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return m.snapshot(), errors.New("正在检查或下载更新，请稍候")
	}
	if m.release == nil {
		m.mu.Unlock()
		return m.snapshot(), errors.New("没有可安装的新版本，请先检查更新")
	}
	m.busy = true
	m.state = updater.StateDownloading
	m.lastErr = ""
	m.progress = updater.Progress{}
	m.mu.Unlock()
	m.emit()

	if windowsInstaller(m.release) {
		if err := m.downloadInstaller(ctx, m.release); err != nil {
			m.mu.Lock()
			m.busy = false
			m.state = updater.StateError
			m.lastErr = err.Error()
			m.mu.Unlock()
			m.emit()
			return m.snapshot(), err
		}
		m.mu.Lock()
		m.busy = false
		m.state = updater.StateReady
		m.lastErr = ""
		m.mu.Unlock()
		m.emit()
		return m.snapshot(), nil
	}

	err := m.updater.DownloadAndInstall(ctx)
	m.mu.Lock()
	m.busy = false
	if err != nil {
		m.state = updater.StateError
		m.lastErr = err.Error()
	} else {
		m.state = updater.StateReady
		m.lastErr = ""
	}
	m.mu.Unlock()
	m.emit()
	return m.snapshot(), err
}

func (m *Manager) Restart(ctx context.Context) error {
	if m == nil || m.initErr != nil {
		return m.initErr
	}
	if err := m.updater.Restart(ctx); err != nil {
		m.setState(updater.StateError, err.Error())
		return err
	}
	return nil
}

func (m *Manager) SetAutoCheck(enabled bool) {
	m.mu.Lock()
	m.autoCheck = enabled
	m.mu.Unlock()
}

func (m *Manager) CheckOnStartup() {
	m.mu.RLock()
	enabled := m.autoCheck && m.initErr == nil
	m.mu.RUnlock()
	if !enabled {
		return
	}
	go func() {
		for attempt := 1; attempt <= 3; attempt++ {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			_, err := m.Check(ctx)
			cancel()
			if err == nil {
				return
			}
			if attempt < 3 {
				time.Sleep(time.Duration(attempt) * 3 * time.Second)
			}
		}
		// A background failure must not leave the UI looking like a broken install.
		m.mu.Lock()
		if m.release == nil && m.state == updater.StateError {
			m.state = updater.StateIdle
			m.lastErr = ""
		}
		m.mu.Unlock()
		m.emit()
	}()
}

func (m *Manager) SetOnUpdateAvailable(fn func(Status)) {
	m.mu.Lock()
	m.onAvailable = fn
	m.mu.Unlock()
}

func (m *Manager) setState(state updater.State, errText string) {
	m.mu.Lock()
	m.state = state
	if errText != "" {
		m.lastErr = errText
	}
	m.mu.Unlock()
	m.emit()
}

func (m *Manager) setRelease(rel *updater.Release, state updater.State) {
	m.mu.Lock()
	m.release = rel
	m.state = state
	m.mu.Unlock()
	m.emit()
}

func (m *Manager) setProgress(p updater.Progress) {
	m.mu.Lock()
	m.progress = p
	if m.state != updater.StateDownloading {
		m.state = updater.StateDownloading
	}
	m.mu.Unlock()
	m.emit()
}

func (m *Manager) emit() {
	if m == nil || m.app == nil {
		return
	}
	m.app.Event.Emit("update:state", m.snapshot())
}

func (m *Manager) String() string {
	s := m.snapshot()
	return fmt.Sprintf("update current=%s latest=%s state=%s", s.CurrentVersion, s.LatestVersion, s.State)
}
