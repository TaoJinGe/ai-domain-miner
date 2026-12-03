package app

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"time"

	"aidomainminer/internal/ai"
	"aidomainminer/internal/checker"
	"aidomainminer/internal/config"
	"aidomainminer/internal/credentials"
	"aidomainminer/internal/miner"
	"aidomainminer/internal/store"
	"aidomainminer/internal/update"
)

type Service struct {
	controller *Controller
}

func NewService(controller *Controller) *Service {
	return &Service{controller: controller}
}

func (s *Service) GetBootstrap() (Bootstrap, error) {
	c := s.controller
	settings := c.Config.Get()
	settings.Aliyun.AccessSecret = ""
	stats, err := c.DB.Stats(context.Background())
	if err != nil {
		return Bootstrap{}, err
	}
	aiSet, aliyunSet := c.credentialsState()
	size := int64(0)
	if info, err := os.Stat(c.DB.Path()); err == nil {
		size = info.Size()
	}
	updateStatus := update.Status{CurrentVersion: c.Version, ReleaseURL: update.ReleasePageURL}
	if c.Update != nil {
		updateStatus = c.Update.Status()
	}
	return Bootstrap{
		Version: c.Version, Platform: runtime.GOOS, AppName: "AI 域名挖掘器",
		DBPath: c.DB.Path(), DataDir: c.Paths.DataDir, LogDir: c.Paths.LogDir, BackupDir: c.Paths.BackupDir,
		Settings: settings, State: c.Engine.Snapshot(), Stats: stats,
		AIKeyConfigured: aiSet, AliyunSecretConfigured: aliyunSet,
		AutostartEnabled: c.AutostartStatus(), ProviderLabel: c.providerLabel(),
		MockMode: settings.Aliyun.Provider == config.ProviderMock, DatabaseSizeBytes: size,
		Update: updateStatus,
	}, nil
}

func (s *Service) GetStats() (store.Stats, error) {
	return s.controller.DB.Stats(context.Background())
}

func (s *Service) GetMinerState() miner.Snapshot {
	return s.controller.Engine.Snapshot()
}

func (s *Service) GetPromptHistory() ([]store.Prompt, error) {
	return s.controller.DB.PromptHistory(context.Background(), 50)
}

func (s *Service) SavePrompt(prompt string) error {
	if len(prompt) > 20000 {
		return errors.New("提示词过长（最多 20000 字符）")
	}
	current := s.controller.Config.Get()
	changed := false
	if current.ActivePromptID > 0 {
		active, err := s.controller.DB.PromptByID(context.Background(), current.ActivePromptID)
		if err == nil && active.Hash != store.PromptHash(prompt) {
			changed = true
		}
	}
	_, err := s.controller.Config.Update(func(settings *config.Settings) error {
		settings.LastPrompt = prompt
		return nil
	})
	if err != nil {
		return err
	}
	if changed {
		if err := s.controller.DB.MarkScoresStale(context.Background()); err != nil {
			return err
		}
		if s.controller.Engine.Snapshot().Status == miner.StatusRunning {
			s.controller.Engine.Pause("提示词已修改，任务已暂停；点击继续后使用新要求运行")
		}
		s.controller.Hub.Publish(s.controller.Engine.Snapshot())
	}
	return nil
}

func (s *Service) SaveSettings(input SettingsInput) (config.Settings, error) {
	c := s.controller
	current := c.Config.Get()
	next := input.Settings
	next.Version = current.Version
	next.DatabasePath = current.DatabasePath
	next.LastPrompt = current.LastPrompt
	next.ActivePromptID = current.ActivePromptID
	next.Aliyun.AccessSecret = ""
	if err := next.Normalize(); err != nil {
		return current, err
	}
	if err := next.Validate(); err != nil {
		return current, err
	}
	if input.ClearAIKey {
		if err := c.Creds.Delete(credentials.KeyAIAPI); err != nil {
			return current, err
		}
	}
	if strings.TrimSpace(input.AIAPIKey) != "" {
		if err := c.Creds.Set(credentials.KeyAIAPI, input.AIAPIKey); err != nil {
			return current, err
		}
	}
	if input.ClearAliyunSecret {
		if err := c.Creds.Delete(credentials.KeyAliyunSecret); err != nil {
			return current, err
		}
	}
	if strings.TrimSpace(input.AliyunAccessSecret) != "" {
		if err := c.Creds.Set(credentials.KeyAliyunSecret, input.AliyunAccessSecret); err != nil {
			return current, err
		}
	}
	saved, err := c.Config.Save(next)
	if err != nil {
		return current, err
	}
	if c.Update != nil {
		c.Update.SetAutoCheck(saved.AutoCheckUpdates)
	}
	if c.Engine.Snapshot().Status == miner.StatusRunning &&
		(!reflect.DeepEqual(current.AI, saved.AI) || !reflect.DeepEqual(current.Aliyun, saved.Aliyun)) {
		c.Engine.Pause("API 设置已更新，任务已暂停；点击继续后使用新设置运行")
	}
	if err := c.ApplyAutostart(); err != nil {
		return saved, fmt.Errorf("设置已保存，但开机启动更新失败: %w", err)
	}
	c.Hub.Publish(c.Engine.Snapshot())
	return saved, nil
}

func (s *Service) TestAI(input SettingsInput) error {
	current := s.controller.Config.Get()
	next := input.Settings
	next.DatabasePath = current.DatabasePath
	next.LastPrompt = current.LastPrompt
	if err := next.Normalize(); err != nil {
		return err
	}
	key := strings.TrimSpace(input.AIAPIKey)
	if key == "" {
		var err error
		key, err = s.controller.Creds.Get(credentials.KeyAIAPI)
		if err != nil {
			return err
		}
	}
	if key == "" {
		return errors.New("请填写 AI API Key")
	}
	client := ai.NewClient(next.AI, key)
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	if err := client.Test(ctx); err != nil {
		return fmt.Errorf("AI 连接测试失败: %w", err)
	}
	return nil
}

func (s *Service) TestAliyun(input SettingsInput) error {
	next := input.Settings
	if err := next.Normalize(); err != nil {
		return err
	}
	if next.Aliyun.Provider == config.ProviderMock {
		return checker.NewMock().Test(context.Background())
	}
	secret := strings.TrimSpace(input.AliyunAccessSecret)
	if secret == "" {
		var err error
		secret, err = s.controller.Creds.Get(credentials.KeyAliyunSecret)
		if err != nil {
			return err
		}
	}
	ali, err := checker.NewAliyun(next.Aliyun, secret)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	if err := ali.Test(ctx); err != nil {
		return fmt.Errorf("阿里云连接测试失败: %w", err)
	}
	return nil
}

func (s *Service) StartMining(prompt string) error {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return errors.New("请输入提示词后再开始挖掘")
	}
	if len(prompt) > 20000 {
		return errors.New("提示词过长（最多 20000 字符）")
	}
	return s.controller.Engine.Start(prompt)
}

func (s *Service) PauseMining() {
	s.controller.Engine.Pause("已手动暂停")
}

func (s *Service) ResumeMining() error {
	return s.controller.Engine.Resume()
}

func (s *Service) StopMining() {
	s.controller.Engine.Stop()
}

func (s *Service) MinimiseWindow() {
	s.controller.MinimiseWindow()
}

func (s *Service) ToggleMaximiseWindow() {
	s.controller.ToggleMaximise()
}

func (s *Service) CloseWindow() {
	s.controller.RequestClose()
}

func (s *Service) ShowMainWindow() {
	s.controller.ShowWindow()
}

func (s *Service) QuitApp() {
	s.controller.Quit()
}

func (s *Service) CopyText(text string) error {
	if len(text) > 8<<20 {
		return errors.New("复制内容过大")
	}
	s.controller.mu.Lock()
	app := s.controller.app
	s.controller.mu.Unlock()
	if app == nil || !app.Clipboard.SetText(text) {
		return errors.New("无法访问系统剪贴板")
	}
	return nil
}

func (s *Service) OpenRegistration(domain string) error {
	name := strings.TrimSpace(domain)
	if name == "" || len(name) > 300 {
		return errors.New("域名不合法")
	}
	link := "https://wanwang.aliyun.com/domain/search?domain=" + url.QueryEscape(name)
	s.controller.mu.Lock()
	app := s.controller.app
	s.controller.mu.Unlock()
	if app == nil {
		return errors.New("窗口尚未就绪")
	}
	return app.Browser.OpenURL(link)
}

func (s *Service) OpenDataFolder() error {
	path := s.controller.Paths.ConfigDir
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer.exe", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	return cmd.Start()
}

func (s *Service) RefreshData() {
	s.controller.Hub.Publish(s.controller.Engine.Snapshot())
}
