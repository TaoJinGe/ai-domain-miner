package app

import (
	"encoding/json"
	"errors"
	"os"
	"runtime"
	"strings"
	"time"

	"aidomainminer/internal/logging"
)

// ExportLogs writes a ZIP with the rolling app log and a redacted diagnostic
// summary. It never includes API keys, Aliyun secrets or the prompt text.
func (s *Service) ExportLogs() (string, error) {
	c := s.controller
	c.mu.Lock()
	app := c.app
	c.mu.Unlock()
	if app == nil {
		return "", errors.New("窗口尚未就绪")
	}
	name := "ai-domain-miner-logs-" + time.Now().Format("20060102-150405") + ".zip"
	path, err := app.Dialog.SaveFile().
		SetMessage("导出诊断日志").
		SetFilename(name).
		AddFilter("ZIP 日志包", "*.zip").
		PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(path) == "" {
		return "", nil
	}
	if !strings.HasSuffix(strings.ToLower(path), ".zip") {
		path += ".zip"
	}
	settings := c.Config.Get()
	meta := map[string]any{
		"version":    c.Version,
		"platform":   runtime.GOOS,
		"arch":       runtime.GOARCH,
		"exportedAt": time.Now().Format(time.RFC3339),
		"logPath":    logging.Path(),
		"aiBaseURL":  settings.AI.BaseURL,
		"aiModel":    settings.AI.Model,
		"generate":   settings.AI.GenerateModelName(),
		"score":      settings.AI.ScoreModelName(),
		"aliyun":     settings.Aliyun.Provider,
		"engine":     c.Engine.Snapshot(),
		"settings":   settings.Summary(),
	}
	metaBytes, _ := json.MarshalIndent(meta, "", "  ")
	if err := logging.ExportZip(path, metaBytes); err != nil {
		return "", err
	}
	if info, err := os.Stat(path); err == nil && info.Size() == 0 {
		return "", errors.New("日志文件为空")
	}
	return path, nil
}
