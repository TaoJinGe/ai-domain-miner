package app

import (
	"fmt"
	"reflect"
	"strings"

	"aidomainminer/internal/config"
	"aidomainminer/internal/credentials"
	"aidomainminer/internal/miner"
)

// SaveSettings persists the settings draft. Window placement is merged from
// the running app so an old draft cannot overwrite tracked bounds.
func (s *Service) SaveSettings(input SettingsInput) (config.Settings, error) {
	c := s.controller
	current := c.Config.Get()
	next := c.mergeWindowBounds(input.Settings)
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
