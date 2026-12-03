package main

import (
	"embed"
	"log"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"aidomainminer/internal/app"
	"aidomainminer/internal/assets"
	"aidomainminer/internal/update"
)

//go:embed all:frontend/dist
var frontendAssets embed.FS

//go:embed VERSION
var embeddedVersion string

var (
	version   = strings.TrimSpace(embeddedVersion)
	buildTime = "dev"
)

func init() {
	application.RegisterEvent[app.MinerEvent]("miner:update")
	application.RegisterEvent[app.Toast]("toast")
	application.RegisterEvent[update.Status]("update:state")
}

func main() {
	controller, err := app.NewController(version)
	if err != nil {
		log.Fatal(err)
	}
	var encryption [32]byte
	copy(encryption[:], []byte("AIDomainMiner.SingleInstance.v1!!"))
	windowsOptions := application.WindowsOptions{
		DisableQuitOnLastWindowClosed: true,
		WebviewUserDataPath:           filepath.Join(controller.Paths.ConfigDir, "webview"),
	}
	wailsApp := application.New(application.Options{
		Name:        "AI Domain Miner",
		Description: "AI 域名挖掘器 - AI 驱动的域名生成、查询与评分工具",
		Icon:        assets.AppIcon,
		Services: []application.Service{
			application.NewService(app.NewService(controller)),
		},
		Assets: application.AssetOptions{
			Handler:        application.AssetFileServerFS(frontendAssets),
			DisableLogging: true,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		Windows: windowsOptions,
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:      "com.aidomainminer.desktop",
			EncryptionKey: encryption,
			ExitCode:      0,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				controller.ShowWindow()
			},
		},
		Flags: map[string]any{
			"version":   version,
			"buildTime": buildTime,
		},
		LogLevel: slog.LevelInfo,
	})
	controller.Attach(wailsApp)
	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}
