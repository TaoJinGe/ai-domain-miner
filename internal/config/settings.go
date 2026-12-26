package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

const (
	ThemeSystem = "system"
	ThemeLight  = "light"
	ThemeDark   = "dark"

	CloseToTray = "tray"
	CloseQuit   = "quit"

	MinimizeTaskbar = "taskbar"
	MinimizeTray    = "tray"

	TrayContinue    = "continue"
	TrayPause       = "pause"
	TrayDelayedStop = "delayed_sleep"

	ProviderAliyun = "aliyun"
	ProviderMock   = "mock"
)

// Settings are the non-secret user preferences persisted as JSON.
type Settings struct {
	Version          int            `json:"version"`
	Theme            string         `json:"theme"`
	StartAtLogin     bool           `json:"startAtLogin"`
	SilentStartup    bool           `json:"silentStartup"`
	CloseBehavior    string         `json:"closeBehavior"`
	MinimizeBehavior string         `json:"minimizeBehavior"`
	StartupWindow    string         `json:"startupWindow"`
	WindowBounds     WindowBounds   `json:"windowBounds"`
	TrayMode         string         `json:"trayMode"`
	TraySleepMinutes int            `json:"traySleepMinutes"`
	DatabasePath     string         `json:"databasePath"`
	LastPrompt       string         `json:"lastPrompt"`
	ActivePromptID   int64          `json:"activePromptId"`
	AutoCheckUpdates bool           `json:"autoCheckUpdates"`
	Aliyun           AliyunSettings `json:"aliyun"`
	AI               AISettings     `json:"ai"`
	Limits           LimitSettings  `json:"limits"`
}

type AliyunSettings struct {
	AccessKeyID  string  `json:"accessKeyId"`
	Endpoint     string  `json:"endpoint"`
	Region       string  `json:"region"`
	Provider     string  `json:"provider"`
	QPS          float64 `json:"qps"`
	Concurrency  int     `json:"concurrency"`
	TimeoutSec   int     `json:"timeoutSec"`
	AccessSecret string  `json:"-"`
}

type AISettings struct {
	BaseURL              string   `json:"baseUrl"`
	Model                string   `json:"model"`
	GenerateModel        string   `json:"generateModel"`
	ScoreModel           string   `json:"scoreModel"`
	Temperature          float64  `json:"temperature"`
	MaxTokens            int      `json:"maxTokens"`
	TimeoutSec           int      `json:"timeoutSec"`
	GeneratePerRound     int      `json:"generatePerRound"`
	ScorePerRound        int      `json:"scorePerRound"`
	Concurrency          int      `json:"concurrency"`
	ReviewHighScores     bool     `json:"reviewHighScores"`
	ReviewThreshold      float64  `json:"reviewThreshold"`
	QualityScore         float64  `json:"qualityScore"`
	CustomGeneratePrompt string   `json:"customGeneratePrompt"`
	CustomScorePrompt    string   `json:"customScorePrompt"`
	MinPrefixLen         int      `json:"minPrefixLen"`
	MaxPrefixLen         int      `json:"maxPrefixLen"`
	Suffixes             []string `json:"suffixes"`
	LengthPinned         bool     `json:"lengthPinned"`
	AllowDigits          bool     `json:"allowDigits"`
	AllowHyphens         bool     `json:"allowHyphens"`
}

type LimitSettings struct {
	MaxScans          int   `json:"maxScans"`
	MaxRuntimeMinutes int   `json:"maxRuntimeMinutes"`
	TargetHighScores  int   `json:"targetHighScores"`
	MaxTokens         int64 `json:"maxTokens"`
	ConsecutiveErrors int   `json:"consecutiveErrors"`
}

func Defaults() Settings {
	return Settings{
		Version:          2,
		Theme:            ThemeSystem,
		AutoCheckUpdates: true,
		CloseBehavior:    CloseToTray,
		MinimizeBehavior: MinimizeTaskbar,
		StartupWindow:    StartupNormal,
		TrayMode:         TrayDelayedStop,
		TraySleepMinutes: 5,
		Aliyun: AliyunSettings{
			Endpoint:    "domain.aliyuncs.com",
			Region:      "cn-hangzhou",
			Provider:    ProviderAliyun,
			QPS:         8,
			Concurrency: 4,
			TimeoutSec:  15,
		},
		AI: AISettings{
			BaseURL:          "https://api.openai.com/v1",
			Model:            "gpt-4o-mini",
			Temperature:      0.7,
			MaxTokens:        8192,
			TimeoutSec:       90,
			GeneratePerRound: 40,
			ScorePerRound:    40,
			Concurrency:      3,
			ReviewHighScores: true,
			ReviewThreshold:  9.0,
			QualityScore:     8.0,
			MinPrefixLen:     2,
			MaxPrefixLen:     15,
			Suffixes:         []string{".com"},
		},
		Limits: LimitSettings{ConsecutiveErrors: 5},
	}
}

func (s *Settings) Normalize() error {
	if s.Version < 2 {
		s.Version = 2
		if !s.AutoCheckUpdates {
			// New in v2: existing installations opt into startup update checks.
			s.AutoCheckUpdates = true
		}
	}
	if s.Theme != ThemeLight && s.Theme != ThemeDark {
		s.Theme = ThemeSystem
	}
	if s.CloseBehavior != CloseQuit {
		s.CloseBehavior = CloseToTray
	}
	if s.MinimizeBehavior != MinimizeTray {
		s.MinimizeBehavior = MinimizeTaskbar
	}
	s.normalizeStartupWindow()
	switch s.TrayMode {
	case TrayContinue, TrayPause, TrayDelayedStop:
	default:
		s.TrayMode = TrayDelayedStop
	}
	switch s.TraySleepMinutes {
	case 0, 1, 5, 10, 30:
	default:
		s.TraySleepMinutes = 5
	}
	s.Aliyun.AccessKeyID = strings.TrimSpace(s.Aliyun.AccessKeyID)
	s.Aliyun.AccessSecret = ""
	s.Aliyun.Endpoint = strings.TrimSpace(s.Aliyun.Endpoint)
	s.Aliyun.Region = strings.TrimSpace(s.Aliyun.Region)
	if s.Aliyun.Endpoint == "" {
		s.Aliyun.Endpoint = "domain.aliyuncs.com"
	}
	if s.Aliyun.Region == "" {
		s.Aliyun.Region = "cn-hangzhou"
	}
	if s.Aliyun.Provider != ProviderMock {
		s.Aliyun.Provider = ProviderAliyun
	}
	s.Aliyun.QPS = clampFloat(s.Aliyun.QPS, 0.2, 100)
	s.Aliyun.Concurrency = clampInt(s.Aliyun.Concurrency, 1, 32)
	s.Aliyun.TimeoutSec = clampInt(s.Aliyun.TimeoutSec, 5, 120)

	ai := &s.AI
	ai.BaseURL = strings.TrimRight(strings.TrimSpace(ai.BaseURL), "/")
	if ai.BaseURL == "" {
		ai.BaseURL = "https://api.openai.com/v1"
	}
	ai.Model = strings.TrimSpace(ai.Model)
	if ai.Model == "" {
		ai.Model = defaultModelForBaseURL(ai.BaseURL)
	}
	if isRetiredMiniMaxModel(ai.Model) && isMiniMaxBaseURL(ai.BaseURL) {
		ai.Model = "MiniMax-M3.1-Flash"
	}
	ai.GenerateModel = strings.TrimSpace(ai.GenerateModel)
	ai.ScoreModel = strings.TrimSpace(ai.ScoreModel)
	if isRetiredMiniMaxModel(ai.GenerateModel) {
		ai.GenerateModel = ""
	}
	if isRetiredMiniMaxModel(ai.ScoreModel) {
		ai.ScoreModel = ""
	}
	ai.Temperature = clampFloat(ai.Temperature, 0, 2)
	ai.MaxTokens = clampInt(ai.MaxTokens, 256, 32000)
	ai.TimeoutSec = clampInt(ai.TimeoutSec, 10, 600)
	ai.GeneratePerRound = clampInt(ai.GeneratePerRound, 10, 40)
	ai.ScorePerRound = clampInt(ai.ScorePerRound, 1, 100)
	ai.Concurrency = clampInt(ai.Concurrency, 1, 16)
	ai.ReviewThreshold = clampFloat(ai.ReviewThreshold, 0, 10)
	if ai.QualityScore <= 0 {
		ai.QualityScore = 8
	}
	ai.QualityScore = clampFloat(ai.QualityScore, 5, 10)
	ai.MinPrefixLen = clampInt(ai.MinPrefixLen, 1, 63)
	ai.MaxPrefixLen = clampInt(ai.MaxPrefixLen, ai.MinPrefixLen, 63)
	ai.Suffixes = normalizeSuffixes(ai.Suffixes)
	if len(ai.Suffixes) == 0 {
		ai.Suffixes = []string{".com"}
	}

	s.Limits.MaxScans = max(0, s.Limits.MaxScans)
	s.Limits.MaxRuntimeMinutes = max(0, s.Limits.MaxRuntimeMinutes)
	s.Limits.TargetHighScores = max(0, s.Limits.TargetHighScores)
	s.Limits.MaxTokens = max(0, s.Limits.MaxTokens)
	s.Limits.ConsecutiveErrors = clampInt(s.Limits.ConsecutiveErrors, 1, 100)
	return nil
}

func (s Settings) Validate() error {
	if len(strings.TrimSpace(s.AI.BaseURL)) == 0 {
		return errors.New("AI Base URL 不能为空")
	}
	if len(s.AI.Suffixes) == 0 {
		return errors.New("至少需要一个域名后缀")
	}
	return nil
}

func (a AISettings) GenerateModelName() string {
	if a.GenerateModel != "" {
		return a.GenerateModel
	}
	return a.Model
}

func (a AISettings) ScoreModelName() string {
	if a.ScoreModel != "" {
		return a.ScoreModel
	}
	return a.Model
}

func (a AISettings) Timeout() time.Duration {
	return time.Duration(a.TimeoutSec) * time.Second
}

func (a AliyunSettings) Timeout() time.Duration {
	return time.Duration(a.TimeoutSec) * time.Second
}

func (s Settings) SleepDuration() time.Duration {
	if s.TraySleepMinutes <= 0 {
		return 0
	}
	return time.Duration(s.TraySleepMinutes) * time.Minute
}

func (s *Settings) EnsureDatabasePath(defaultPath string) {
	p := strings.TrimSpace(s.DatabasePath)
	if p == "" {
		s.DatabasePath = defaultPath
		return
	}
	if abs, err := filepath.Abs(p); err == nil {
		s.DatabasePath = abs
	}
}

func normalizeSuffixes(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, raw := range in {
		for _, part := range strings.Split(raw, ",") {
			s := strings.ToLower(strings.TrimSpace(part))
			s = strings.TrimPrefix(s, "*")
			if s == "" {
				continue
			}
			if !strings.HasPrefix(s, ".") {
				s = "." + s
			}
			if strings.ContainsAny(s, " /\\@:") || strings.Count(s, ".") != 1 {
				continue
			}
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

func (s Settings) Summary() string {
	return fmt.Sprintf("theme=%s provider=%s qps=%.1f gen=%d", s.Theme, s.Aliyun.Provider, s.Aliyun.QPS, s.AI.GeneratePerRound)
}
