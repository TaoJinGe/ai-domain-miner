package update

import (
	"errors"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

var errInvalidPublicKey = errors.New("update: invalid embedded signing public key")

// Status is the complete update state exposed to the frontend.
type Status struct {
	CurrentVersion  string        `json:"currentVersion"`
	LatestVersion   string        `json:"latestVersion"`
	State           updater.State `json:"state"`
	UpdateAvailable bool          `json:"updateAvailable"`
	Ready           bool          `json:"ready"`
	AutoCheck       bool          `json:"autoCheck"`
	Notes           string        `json:"notes"`
	PublishedAt     string        `json:"publishedAt"`
	Artifact        string        `json:"artifact"`
	ReleaseURL      string        `json:"releaseUrl"`
	Error           string        `json:"error"`
	BytesWritten    int64         `json:"bytesWritten"`
	TotalBytes      int64         `json:"totalBytes"`
	Percent         float64       `json:"percent"`
	Provider        string        `json:"provider"`
}

func (m *Manager) snapshot() Status {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s := Status{
		CurrentVersion: m.current,
		State:          m.state,
		AutoCheck:      m.autoCheck,
		ReleaseURL:     ReleasePageURL,
		Error:          m.lastErr,
		BytesWritten:   m.progress.Written,
		TotalBytes:     m.progress.Total,
		Provider:       m.progress.Provider,
	}
	if m.release != nil {
		s.LatestVersion = m.release.Version
		s.Notes = m.release.Notes
		s.Artifact = m.release.Artifact.Filename
		if !m.release.PublishedAt.IsZero() {
			s.PublishedAt = m.release.PublishedAt.Format(time.RFC3339)
		}
		s.UpdateAvailable = m.state == updater.StateAvailable ||
			m.state == updater.StateDownloading ||
			m.state == updater.StateVerifying ||
			m.state == updater.StateInstalling ||
			m.state == updater.StateReady
	}
	s.Ready = m.state == updater.StateReady
	if m.state == updater.StateUpToDate {
		s.LatestVersion = m.current
	}
	if s.TotalBytes > 0 {
		s.Percent = float64(s.BytesWritten) / float64(s.TotalBytes) * 100
		if s.Percent > 100 {
			s.Percent = 100
		}
	}
	return s
}
