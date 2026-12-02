package app

import (
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"

	"aidomainminer/internal/assets"
	"aidomainminer/internal/config"
	"aidomainminer/internal/miner"
)

func (c *Controller) setupTray() {
	c.mu.Lock()
	app := c.app
	c.mu.Unlock()
	if app == nil {
		return
	}
	tray := app.SystemTray.New()
	tray.SetTooltip("AI 域名挖掘器")
	if runtime.GOOS == "darwin" {
		tray.SetTemplateIcon(assets.TrayTemplate)
	} else {
		tray.SetIcon(assets.TrayIcon)
	}
	menu := application.NewMenu()
	menu.Add("打开主界面").OnClick(func(*application.Context) { c.ShowWindow() })
	c.trayStart = menu.Add("开始挖掘").OnClick(func(*application.Context) { c.startFromTray() })
	c.trayPause = menu.Add("暂停挖掘").OnClick(func(*application.Context) {
		c.Engine.Pause("已从托盘暂停")
	})
	menu.AddSeparator()
	menu.Add("退出软件").OnClick(func(*application.Context) { c.Quit() })
	tray.SetMenu(menu)
	tray.OnClick(func() { c.ShowWindow() })
	c.mu.Lock()
	c.tray = tray
	c.mu.Unlock()
	c.updateTrayState(c.Engine.Snapshot())
}

func (c *Controller) startFromTray() {
	settings := c.Config.Get()
	prompt := settings.LastPrompt
	if prompt == "" {
		c.ShowWindow()
		c.toast("请先在主界面输入提示词", "warning")
		return
	}
	state := c.Engine.Snapshot()
	if state.Status == miner.StatusRunning {
		return
	}
	var err error
	if state.Status == miner.StatusPaused || state.Status == miner.StatusSleeping {
		err = c.Engine.Resume()
	} else {
		err = c.Engine.Start(prompt)
	}
	if err != nil {
		c.ShowWindow()
		c.toast(err.Error(), "error")
	}
}

func (c *Controller) updateTrayState(state miner.Snapshot) {
	c.mu.Lock()
	start, pause := c.trayStart, c.trayPause
	c.mu.Unlock()
	if start != nil {
		start.SetEnabled(state.Status != miner.StatusRunning)
	}
	if pause != nil {
		pause.SetEnabled(state.Status == miner.StatusRunning)
	}
}

func (c *Controller) ApplyAutostart() error {
	app := c.app
	if app == nil {
		return nil
	}
	settings := c.Config.Get()
	if !settings.StartAtLogin {
		return app.Autostart.Disable()
	}
	args := []string{}
	if settings.SilentStartup {
		args = append(args, "--silent")
	}
	return app.Autostart.EnableWithOptions(application.AutostartOptions{
		Identifier: "AIDomainMiner",
		Arguments:  args,
	})
}

func (c *Controller) AutostartStatus() bool {
	c.mu.Lock()
	app := c.app
	c.mu.Unlock()
	if app == nil {
		return false
	}
	enabled, err := app.Autostart.IsEnabled()
	return err == nil && enabled
}

func (c *Controller) providerLabel() string {
	if c.Config.Get().Aliyun.Provider == config.ProviderMock {
		return "模拟查询（仅测试）"
	}
	return "阿里云 CheckDomain"
}
