package app

import (
	"context"
	"errors"
	"time"

	"aidomainminer/internal/update"
)

func (s *Service) GetUpdateStatus() update.Status {
	if s.controller.Update == nil {
		return update.Status{CurrentVersion: s.controller.Version}
	}
	return s.controller.Update.Status()
}

func (s *Service) CheckForUpdates() (update.Status, error) {
	if s.controller.Update == nil {
		return update.Status{}, errors.New("更新模块未初始化")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	return s.controller.Update.Check(ctx)
}

func (s *Service) DownloadAndInstallUpdate() (update.Status, error) {
	if s.controller.Update == nil {
		return update.Status{}, errors.New("更新模块未初始化")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	return s.controller.Update.DownloadAndInstall(ctx)
}

func (s *Service) RestartToUpdate() error {
	if s.controller.Update == nil {
		return errors.New("更新模块未初始化")
	}
	// Windows 下载的是安装程序：直接启动向导并退出，由向导完成覆盖安装。
	if s.controller.Update.InstallerReady() {
		return s.controller.Update.LaunchInstaller()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return s.controller.Update.Restart(ctx)
}

func (s *Service) OpenReleasePage() error {
	c := s.controller
	c.mu.Lock()
	app := c.app
	c.mu.Unlock()
	if app == nil {
		return errors.New("窗口尚未就绪")
	}
	return app.Browser.OpenURL(update.ReleasePageURL)
}
