package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"aidomainminer/internal/backup"
	"aidomainminer/internal/config"
	"aidomainminer/internal/miner"
)

func (s *Service) BackupData() (BackupInfo, error) {
	c := s.controller
	c.mu.Lock()
	app := c.app
	c.mu.Unlock()
	if app == nil {
		return BackupInfo{}, errors.New("窗口尚未就绪")
	}
	name := "ai-domain-miner-" + time.Now().Format("20060102-150405") + ".zip"
	path, err := app.Dialog.SaveFile().
		SetMessage("完整数据备份").
		SetFilename(name).
		AddFilter("备份文件", "*.zip").
		PromptForSingleSelection()
	if err != nil {
		return BackupInfo{}, err
	}
	if strings.TrimSpace(path) == "" {
		return BackupInfo{}, nil
	}
	if !strings.HasSuffix(strings.ToLower(path), ".zip") {
		path += ".zip"
	}
	info, err := backup.Create(context.Background(), c.DB, c.Config.Get(), c.Version, path)
	if err != nil {
		return BackupInfo{}, err
	}
	return toBackupInfo(info), nil
}

func (s *Service) ChooseBackup() (BackupInfo, error) {
	c := s.controller
	c.mu.Lock()
	app := c.app
	c.mu.Unlock()
	if app == nil {
		return BackupInfo{}, errors.New("窗口尚未就绪")
	}
	path, err := app.Dialog.OpenFile().
		SetTitle("选择完整备份文件").
		AddFilter("AI 域名挖掘器备份", "*.zip").
		PromptForSingleSelection()
	if err != nil {
		return BackupInfo{}, err
	}
	if strings.TrimSpace(path) == "" {
		return BackupInfo{}, nil
	}
	info, err := backup.Inspect(path)
	if err != nil {
		return BackupInfo{}, err
	}
	return toBackupInfo(info), nil
}

func (s *Service) RestoreBackup(path, mode string) (RestoreResult, error) {
	c := s.controller
	if strings.TrimSpace(path) == "" {
		return RestoreResult{}, errors.New("未选择备份文件")
	}
	if mode != "merge" && mode != "replace" {
		return RestoreResult{}, errors.New("未知的恢复方式")
	}
	info, err := backup.Inspect(path)
	if err != nil {
		return RestoreResult{}, err
	}
	if c.Engine.Snapshot().Status == miner.StatusRunning {
		c.Engine.Pause("正在恢复备份，任务已暂停")
	}
	c.Engine.Stop()
	result := RestoreResult{Path: path, Mode: mode}
	if mode == "replace" {
		safety, err := backup.Create(context.Background(), c.DB, c.Config.Get(), c.Version,
			filepath.Join(c.Paths.BackupDir, "pre-restore-"+time.Now().Format("20060102-150405")+".zip"))
		if err != nil {
			return result, fmt.Errorf("覆盖恢复前自动备份失败，已中止: %w", err)
		}
		result.SafetyBackup = safety.Path
	}
	dbPath, err := backup.ExtractDatabase(path)
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(filepath.Dir(dbPath))
	if mode == "merge" {
		imported, err := c.DB.MergeSource(context.Background(), dbPath)
		if err != nil {
			return result, err
		}
		result.Imported = imported
	} else {
		if err := c.DB.ReplaceFrom(context.Background(), dbPath); err != nil {
			return result, err
		}
		result.Imported = info.Domains
	}
	if mode == "replace" {
		if restored, err := backup.ReadSettings(path); err == nil && restored != nil {
			current := c.Config.Get()
			restored.DatabasePath = current.DatabasePath
			restored.Aliyun.AccessKeyID = current.Aliyun.AccessKeyID
			restored.Aliyun.AccessSecret = ""
			if err := c.Config.SaveRaw(*restored); err != nil {
				return result, fmt.Errorf("数据已恢复，但写入设置失败: %w", err)
			}
		}
	}
	c.Engine.Init(context.Background())
	c.Hub.Publish(c.Engine.Snapshot())
	if err := c.ApplyAutostart(); err != nil {
		return result, fmt.Errorf("数据已恢复，但更新开机启动失败: %w", err)
	}
	return result, nil
}

func toBackupInfo(in backup.Info) BackupInfo {
	return BackupInfo{
		Path: in.Path, CreatedAt: in.CreatedAt, AppVersion: in.AppVersion,
		Schema: in.Schema, Domains: in.Domains, Prompts: in.Prompts,
		Tokens: in.Tokens, SizeBytes: in.SizeBytes,
	}
}

func (s *Service) DefaultSettings() config.Settings {
	return config.Defaults()
}
