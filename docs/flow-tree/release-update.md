# FLOW_TREE —— 发布与软件更新

## FLOW_ID：UPDATE_CHECK_001

- 功能名称：检查正式版本与显示更新日志
- 入口页面：设置 → 软件更新；应用启动（自动检查开启时）
- 触发点：「检查更新」按钮 / `ApplicationStarted` 自动检查
- 前端文件：`frontend/src/components/settings/UpdateSettings.vue`、`SettingsDialog.vue`、`frontend/src/api.ts`
- 前端函数或事件：`check` → `Service.CheckForUpdates`；`Events.On("update:state")`
- API/后端入口：Wails binding `Service.CheckForUpdates`、`Service.GetUpdateStatus`
- 后端核心文件：`internal/update/manager.go`、`provider.go`、`web_lookup.go`、`constants.go`、`internal/app/controller.go`、`service_update.go`
- 数据影响：不写业务数据库；只读 settings.autoCheckUpdates；读取 `github.com/<repo>/releases/latest/download/SHA256SUMS.txt`（不走 `api.github.com`，避免每小时 60 次限额）
- 状态变化：idle/checking → available 或 up-to-date 或 error；不自动下载
- 关联功能：SETTINGS_SAVE_001、UPDATE_INSTALL_001、UPDATE_MANUAL_DOWNLOAD_001
- 风险等级：低（只检查，不消耗 AI/阿里云额度；不占用 API 配额）
- 验证方式：v1.0.0 Release 存在时当前版本显示最新；旧版本显示 latest/notes；断网/资产缺失显示明确错误；`AIDM_LIVE_UPDATE=1 go test ./internal/update -run TestLiveLookup`

## FLOW_ID：UPDATE_INSTALL_001

- 功能名称：下载安装程序、校验并启动安装向导（Windows）
- 入口页面：设置 → 软件更新 →「立即更新」→「运行安装程序」
- 触发点：用户确认下载；下载完成后点击运行安装程序
- 前端文件：`UpdateSettings.vue`
- 前端函数或事件：`install` → `Service.DownloadAndInstallUpdate`；`restart` → `Service.RestartToUpdate`
- API/后端入口：Wails binding `Service.DownloadAndInstallUpdate`、`Service.RestartToUpdate`
- 后端核心文件：`internal/update/manager.go`、`provider.go`、`installer.go`、`internal/app/service_update.go`
- 数据影响：不触碰 SQLite、settings.json、系统凭据；安装程序写到系统临时目录，安装完成后由 Inno 覆盖程序文件，数据目录保留
- 状态变化：downloading → verifying → ready →「运行安装程序」启动向导 → 本程序退出；非 Windows 或仅压缩包时回退 Wails 替换流程
- 关联功能：UPDATE_CHECK_001；校验失败删除临时文件并保留当前版本
- 风险等级：高（可执行文件替换、权限、SmartScreen）
- 验证方式：旧版本检查 → 下载进度 → 复核 SHA-256/Ed25519 → 安装向导出现 → 向导中关闭本软件后安装完成 → 版本与数据保留；断网、坏包、缺签名必须失败

## FLOW_ID：UPDATE_MANUAL_DOWNLOAD_001

- 功能名称：前往 GitHub 发布页面手动下载
- 入口页面：设置 → 软件更新
- 触发点：「前往发布页面下载」按钮
- 前端文件：`UpdateSettings.vue`
- 前端函数或事件：`openRelease` → `Service.OpenReleasePage`
- API/后端入口：Wails binding `Service.OpenReleasePage`；Wails Browser
- 后端核心文件：`internal/app/service_update.go`、`internal/update/constants.go`
- 数据影响：无
- 状态变化：无
- 关联功能：UPDATE_CHECK_001
- 风险等级：低（用户自行下载安装）
- 验证方式：点击后打开 `https://github.com/TaoJinGe/ai-domain-miner/releases/latest`

## FLOW_ID：RELEASE_PUBLISH_001

- 功能名称：标签触发的 GitHub 自动构建与正式发布
- 入口页面：GitHub Actions / `git push origin vX.Y.Z`
- 触发点：推送 `v*` 标签（或手动 workflow_dispatch）
- 前端文件：无
- 前端函数或事件：无
- API/后端入口：GitHub Actions、GitHub Releases API
- 后端核心文件：`.github/workflows/release.yml`、`tools/setversion/main.go`、`tools/release-manifest/main.go`、`tools/release-notes/main.go`、`build/*/Taskfile.yml`
- 数据影响：无用户数据；生成 Windows x64/ARM64、macOS Universal、Linux x64 产物，`SHA256SUMS.txt` 与 `.sig`
- 状态变化：源码 tag → 构建 → 校验 → 公开源码仓库 Release；页面由实际 Assets 自动生成
- 关联功能：BUILD_PACKAGE_001、UPDATE_CHECK_001
- 风险等级：高（公开分发、签名密钥、发布权限）
- 验证方式：Actions 全部成功；公开 Release 含安装包、更新包、校验和、签名；页面只链接实际 Assets；客户端能检测到该版本；普通 push 不触发 Release
