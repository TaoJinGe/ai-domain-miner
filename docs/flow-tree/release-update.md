# FLOW_TREE —— 发布与软件更新

## FLOW_ID：UPDATE_CHECK_001

- 功能名称：检查正式版本与显示更新日志
- 入口页面：设置 → 软件更新；应用启动（自动检查开启时）
- 触发点：「检查更新」按钮 / `ApplicationStarted` 自动检查
- 前端文件：`frontend/src/components/settings/UpdateSettings.vue`、`SettingsDialog.vue`、`frontend/src/api.ts`
- 前端函数或事件：`check` → `Service.CheckForUpdates`；`Events.On("update:state")`
- API/后端入口：Wails binding `Service.CheckForUpdates`、`Service.GetUpdateStatus`
- 后端核心文件：`internal/update/manager.go`、`provider.go`、`constants.go`、`internal/app/controller.go`、`service_update.go`
- 数据影响：不写业务数据库；只读 settings.autoCheckUpdates；读取公开 GitHub Releases
- 状态变化：idle/checking → available 或 up-to-date 或 error；不自动下载
- 关联功能：SETTINGS_SAVE_001、UPDATE_INSTALL_001、UPDATE_MANUAL_DOWNLOAD_001
- 风险等级：低（只检查，不消耗 AI/阿里云额度；GitHub API 限流）
- 验证方式：v1.0.0 Release 存在时当前版本显示最新；旧版本显示 latest/notes；错误显示原因

## FLOW_ID：UPDATE_INSTALL_001

- 功能名称：应用内下载、校验、替换并重启
- 入口页面：设置 → 软件更新 →「立即更新」→「重启并完成更新」
- 触发点：用户确认下载；更新就绪后重启
- 前端文件：`UpdateSettings.vue`
- 前端函数或事件：`install` → `Service.DownloadAndInstallUpdate`；`restart` → `Service.RestartToUpdate`
- API/后端入口：Wails binding `Service.DownloadAndInstallUpdate`、`Service.RestartToUpdate`
- 后端核心文件：`internal/update/manager.go`、`provider.go`、Wails v3 `pkg/updater`
- 数据影响：不触碰 SQLite、settings.json、系统凭据；更新包只替换应用可执行文件/应用包
- 状态变化：downloading → verifying → installing → ready → 进程退出并由 helper 原子替换后重启
- 关联功能：UPDATE_CHECK_001；失败保留当前可执行版本
- 风险等级：高（可执行文件替换、权限、签名）
- 验证方式：旧版本检查 → 下载进度 → SHA-256/Ed25519 通过 → 重启后版本变化 → 数据/密钥仍在；网络中断、坏包、缺签名必须失败且旧版仍可启动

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
- 验证方式：点击后打开 `https://github.com/TaoJinGe/ai-domain-miner-releases/releases/latest`

## FLOW_ID：RELEASE_PUBLISH_001

- 功能名称：标签触发的 GitHub 自动构建与正式发布
- 入口页面：GitHub Actions / `git push origin vX.Y.Z`
- 触发点：推送 `v*` 标签（或手动 workflow_dispatch）
- 前端文件：无
- 前端函数或事件：无
- API/后端入口：GitHub Actions、GitHub Releases API
- 后端核心文件：`.github/workflows/release.yml`、`tools/setversion/main.go`、`tools/release-manifest/main.go`、`tools/release-notes/main.go`、`build/*/Taskfile.yml`
- 数据影响：无用户数据；生成 Windows x64/ARM64、macOS Universal、Linux x64 产物，`SHA256SUMS.txt` 与 `.sig`
- 状态变化：源码 tag → 构建 → 校验 → 公开 release-only 仓库 Release；页面由实际 Assets 自动生成
- 关联功能：BUILD_PACKAGE_001、UPDATE_CHECK_001
- 风险等级：高（公开分发、签名密钥、发布权限）
- 验证方式：Actions 全部成功；公开 Release 含安装包、更新包、校验和、签名；页面只链接实际 Assets；客户端能检测到该版本；普通 push 不触发 Release
