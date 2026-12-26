# TREE_MAP —— internal/app

应用装配层。所有文件只与 UI 绑定、Wails 生命周期、系统托盘相关；业务规则在 `internal/miner`、`internal/store`。

| 文件 | 职责 | 关联 FLOW_ID / 修改影响 |
| --- | --- | --- |
| `controller.go` | 控制器：初始化设置/数据库/引擎/更新管理器、窗口与托盘装配、启动窗口模式、隐藏/休眠/退出、清理单次执行 | APP_SINGLE_INSTANCE_001、STARTUP_WINDOW_001、TRAY_CLOSE_HIDE_001、TRAY_SLEEP_001、APP_QUIT_001、UPDATE_CHECK_001 |
| `service.go` | Wails 绑定核心服务：Bootstrap、统计、阿里云连接测试、开始/暂停/继续/停止、窗口操作、剪贴板、注册商页面 | SETTINGS_TEST_ALIYUN_001、MINER_START_001、MINER_PAUSE_001、MINER_RESUME_001、MINER_STOP_001 |
| `service_settings.go` | 设置保存绑定入口：草稿保存、窗口位置合并、密钥更新、自动启动应用 | SETTINGS_SAVE_001、STARTUP_WINDOW_001、AUTOSTART_001 |
| `service_ai.go` | AI 连接测试、读取 `/models` 可用模型、解析设置与系统凭据 | SETTINGS_TEST_AI_001 |
| `service_update.go` | 更新状态、检查、下载安装、重启、打开公开 Release 页 | UPDATE_CHECK_001、UPDATE_INSTALL_001、UPDATE_MANUAL_DOWNLOAD_001 |
| `service_links.go` | 固定阿里云 AccessKey / CheckDomain 文档 URL，调用系统浏览器 | SETTINGS_ALIYUN_HELP_001 |
| `service_data.go` | 域名分页、手动重查/重评、TXT/CSV 导入导出、清空历史 | DOMAIN_LIST_001、DATA_IMPORT_001、DATA_EXPORT_001、MINER_MANUAL_REQUERY_001、MINER_MANUAL_RESCORE_001 |
| `service_suffix.go` | 首页后缀选择写回设置，运行中任务自动暂停 | SUFFIX_PICK_001 |
| `service_length.go` | 首页前缀长度写回设置并标记为手动设定 | GEN_LENGTH_001 |
| `service_backup.go` | 完整备份、选择备份、合并/覆盖恢复、恢复前安全备份 | DATA_BACKUP_001、DATA_RESTORE_001 |
| `service_logs.go` | 导出诊断日志 ZIP：滚动日志、版本、引擎状态与脱敏配置摘要 | SETTINGS_LOG_EXPORT_001 |
| `dto.go` | 前后端 DTO：设置输入、Bootstrap（含 update 状态）、导出/导入结果 | 绑定契约 |
| `events.go` | Go→前端事件合并，限制统计查询频率；Toast 事件 | 实时 UI 更新 |
| `providers.go` | 读取设置与系统凭据，构建 AI Client 与 Checker | 运行准备；禁止在此打印密钥 |
| `window.go` | 主窗口参数、启动窗口状态、屏幕尺寸限制、关闭 Hook、最小化事件 | STARTUP_WINDOW_001、WINDOW_MINIMIZE_001、TRAY_CLOSE_HIDE_001 |
| `window_bounds.go` | 上次窗口位置/尺寸防抖保存、屏幕工作区校正、保存设置时合并窗口边界 | STARTUP_WINDOW_001 |
| `tray.go` | 系统托盘、菜单、托盘启动/暂停、开机启动应用、状态菜单项 | TRAY_SHOW_001、AUTOSTART_001 |
| `service_backup_test.go` | 备份/合并/覆盖恢复服务集成测试 | 测试文件；不计入运行时 |
