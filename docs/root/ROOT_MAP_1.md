# ROOT_MAP_1 —— 后端与构建入口

本文件覆盖项目根入口、Go 后端模块与构建配置。前端索引见 `ROOT_MAP_2.md`。
所有路径均对应真实文件；“影响”列说明修改时可能波及的链路。

## 根入口

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/main.go` | Wails 3 应用入口：创建 Controller、注册单实例/窗口/服务、嵌入前端资源 | 启动、单实例、资源嵌入（FLOW_ID：APP_SINGLE_INSTANCE_001） |
| `/go.mod` | Go 模块与固定依赖版本 | 所有后端构建 |
| `/go.sum` | Go 依赖校验和，自动生成 | 依赖一致性 |
| `/README.md` | 默认简体中文项目介绍、构建/下载/安全说明 | 仓库首页 |
| `/README.en.md` | English introduction with language switcher | 仓库首页 |
| `/README.es.md` | Introducción en español con selector de idioma | 仓库首页 |
| `/README.ja.md` | 日本語介绍 | 仓库首页 |
| `/README.zh-TW.md` | 繁體中文介紹 | 仓库首页 |
| `/VERSION` | 应用语义化版本，编译时嵌入 | 版本显示、更新检查、发布 |
| `/Taskfile.yml` | Wails 构建/运行/打包任务入口 | Windows/macOS/Linux 构建 |
| `/build/` | Wails 平台构建配置、图标、安装包脚本 | 构建、安装包、图标（FLOW_ID：BUILD_PACKAGE_001） |
| `/.github/workflows/release.yml` | 正式标签触发的多平台构建、签名、公开 Release 发布 | 发布（FLOW_ID：RELEASE_PUBLISH_001） |

## internal/app

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/internal/app/` | 应用装配目录，负责 Wails 控制器、绑定服务、窗口、托盘与事件通知 | 所有 UI 动作与进程生命周期 |
| `/internal/app/controller.go` | 应用控制器：生命周期、托盘、窗口、启动窗口模式、休眠、退出、更新管理器装配 | 启动/关闭/休眠/单实例/更新检查（FLOW_ID：STARTUP_WINDOW_001、TRAY_CLOSE_HIDE_001、TRAY_SLEEP_001、APP_QUIT_001、UPDATE_CHECK_001） |
| `/internal/app/service.go` | 绑定给前端的核心服务：Bootstrap、统计、测试连接、挖掘控制、窗口操作 | 全部 UI 动作（FLOW_ID：SETTINGS_TEST_ALIYUN_001、MINER_START_001） |
| `/internal/app/service_settings.go` | 设置保存绑定入口：设置草稿合并窗口位置、密钥更新、自动启动应用 | 设置保存（FLOW_ID：SETTINGS_SAVE_001、STARTUP_WINDOW_001、AUTOSTART_001） |
| `/internal/app/service_update.go` | 更新检查、下载安装、重启、打开发布页的绑定入口 | 软件更新（FLOW_ID：UPDATE_CHECK_001、UPDATE_INSTALL_001、UPDATE_MANUAL_DOWNLOAD_001） |
| `/internal/app/service_links.go` | 固定官方 URL 的阿里云 AccessKey / CheckDomain 文档打开入口 | 阿里云帮助（FLOW_ID：SETTINGS_ALIYUN_HELP_001） |
| `/internal/app/service_data.go` | 域名分页、导入导出、手动重查/重评、清理数据 | 结果表格与数据导入导出（FLOW_ID：DOMAIN_LIST_001、DATA_IMPORT_001、DATA_EXPORT_001） |
| `/internal/app/service_suffix.go` | 首页后缀选择写回设置，运行中任务自动暂停 | 生成约束（FLOW_ID：SUFFIX_PICK_001） |
| `/internal/app/service_length.go` | 首页前缀长度写回设置并标记手动设定 | 生成约束（FLOW_ID：GEN_LENGTH_001） |
| `/internal/app/service_backup.go` | 完整备份/恢复的 UI 服务入口 | 备份恢复（FLOW_ID：DATA_BACKUP_001、DATA_RESTORE_001） |
| `/internal/app/service_logs.go` | 导出诊断日志 ZIP（滚动日志、引擎状态、脱敏配置） | 日志导出（FLOW_ID：SETTINGS_LOG_EXPORT_001） |
| `/internal/app/dto.go` | 前端绑定 DTO：Bootstrap/SettingsInput/导入导出结果 | 前后端契约 |
| `/internal/app/events.go` | Go→前端事件合并（miner:update/toast），限制统计查询频率 | 实时 UI 更新 |
| `/internal/app/providers.go` | 用当前设置和系统凭据构建 AI/查询 Provider | 运行配置、凭据读取 |
| `/internal/app/window.go` | 主窗口选项、启动窗口状态（普通/最大化/最小化/上次位置）、关闭 Hook、最小化行为、屏幕尺寸约束 | 窗口行为（FLOW_ID：STARTUP_WINDOW_001、WINDOW_MINIMIZE_001、TRAY_CLOSE_HIDE_001） |
| `/internal/app/window_bounds.go` | 上次窗口位置/尺寸的防抖持久化、屏幕工作区校正、保存设置时合并窗口边界 | 启动窗口恢复（FLOW_ID：STARTUP_WINDOW_001） |
| `/internal/app/tray.go` | 系统托盘菜单、托盘启动/暂停、开机启动应用 | 托盘与开机启动（FLOW_ID：TRAY_SHOW_001、AUTOSTART_001） |
| `/internal/app/service_backup_test.go` | 备份恢复服务集成测试 | 测试 |

## internal/logging

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/internal/logging/logger.go` | 滚动 app.log、脱敏、诊断日志 ZIP 打包 | 运行诊断（FLOW_ID：SETTINGS_LOG_EXPORT_001）；禁止写入密钥或提示词全文 |

## internal/miner

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/internal/miner/` | 自动挖掘目录，负责循环状态机、限流 Worker、评分与手动补查 | 持续任务与 API 费用 |
| `/internal/miner/engine_types.go` | 引擎状态/阶段、快照、Provider 接口、内存字段 | 状态机契约（FLOW_ID：MINER_START_001） |
| `/internal/miner/engine_lifecycle.go` | 启动/恢复/暂停/停止/休眠、状态持久化 | 任务生命周期（FLOW_ID：MINER_START_001、MINER_PAUSE_001、MINER_RESUME_001、MINER_STOP_001） |
| `/internal/miner/engine_prompt.go` | 提示词激活、评分失效标记与上次提示词保存 | 提示词切换（FLOW_ID：MINER_START_001、SETTINGS_PROMPT_AUTOSAVE_001） |
| `/internal/miner/engine_loop.go` | 自动循环、限制检查、错误退避 | 持续挖掘（FLOW_ID：MINER_LOOP_001） |
| `/internal/miner/generate.go` | 生成轮次、规范化去重、低命中自适应、Token 统计 | 生成与去重（FLOW_ID：MINER_LOOP_001） |
| `/internal/miner/scan.go` | 查询 Worker Pool、统一限流、查询结果批写、致命错误暂停 | 阿里云扫描（FLOW_ID：MINER_LOOP_001） |
| `/internal/miner/score.go` | 评分分批并发、二次复核、未覆盖域名延后 | AI 评分（FLOW_ID：MINER_LOOP_001） |
| `/internal/miner/manual.go` | 空闲状态下手动重查/重评的一次性任务 | 手动操作（FLOW_ID：MINER_MANUAL_REQUERY_001、MINER_MANUAL_RESCORE_001） |
| `/internal/miner/limiter.go` | 共享 QPS 节拍器，不额外创建无限 Goroutine | 查询限流 |
| `/internal/miner/engine_test.go` | 完整引擎、暂停恢复、持久化、手动操作测试 | 测试 |

## internal/store

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/internal/store/` | SQLite 数据访问目录，负责迁移、域名、队列、提示词、统计、备份恢复 | 所有持久化与历史数据 |
| `/internal/store/db.go` | SQLite 连接、WAL 配置、迁移、完整性检查、时间/空值辅助 | 数据库结构与启动 |
| `/internal/store/models.go` | Domain/Query/Stats/Prompt 结构与状态常量 | 查询/UI 模型 |
| `/internal/store/domains_write.go` | 生成域名事务写入、去重、队列、评分/查询结果写入 | 核心数据写入（FLOW_ID：MINER_LOOP_001） |
| `/internal/store/domains_query.go` | 分页、筛选、排序、搜索、导出查询 | 结果表格（FLOW_ID：DOMAIN_LIST_001） |
| `/internal/store/prompts.go` | 提示词版本、激活版本、评分 stale 标记 | 提示词历史（FLOW_ID：SETTINGS_PROMPT_AUTOSAVE_001） |
| `/internal/store/queue.go` | 待扫描/待评分队列查询与延后 | 崩溃恢复 |
| `/internal/store/checks.go` | 查询结果批量写入事务 | 查询落库 |
| `/internal/store/stats.go` | 统计聚合与记录数 | 顶部/底部统计 |
| `/internal/store/state.go` | 运行状态 key-value 持久化 | 重启恢复 |
| `/internal/store/merge.go` | 备份合并恢复（提示词映射、去重） | 合并恢复（FLOW_ID：DATA_RESTORE_001） |
| `/internal/store/restore.go` | 覆盖恢复、数据库快照、校验 | 覆盖恢复（FLOW_ID：DATA_RESTORE_001） |
| `/internal/store/recent.go` | 最近域名采样、按 ID 取待处理项 | 生成去重/手动操作 |
| `/internal/store/scores.go` | 编辑提示词时将已有评分标记 stale | 评分版本语义 |
| `/internal/store/store_test.go` | 存储层核心测试 | 测试 |

## 其他后端模块

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/internal/ai/` | AI 调用目录，负责 OpenAI Compatible 客户端、提示词与解析 | 生成/评分费用与质量 |
| `/internal/checker/` | 域名注册查询目录，统一接口 + 阿里云 + 明确测试 Mock | 真实/模拟注册状态 |
| `/internal/backup/` | ZIP 备份目录，负责快照封装、校验与提取 | 备份恢复安全 |
| `/internal/config/` | 非敏感设置与本地路径目录 | 所有运行参数 |
| `/internal/credentials/` | 系统凭据目录，封装 Windows/macOS 密钥存储 | 密钥安全 |
| `/internal/domain/` | 域名格式与 IDN 校验目录 | 生成/导入格式 |
| `/internal/exporter/` | TXT/CSV 导入导出目录 | 数据迁移 |
| `/internal/assets/` | 嵌入图标目录 | 程序/托盘图标 |
| `/internal/update/` | Wails v3 更新管理器、公开 GitHub Releases Provider、Ed25519 验签 | 软件更新（FLOW_ID：UPDATE_CHECK_001、UPDATE_INSTALL_001） |
| `/internal/update/constants.go` | 源码/发布仓库、发布页、校验文件名与固定公钥 | 更新源与信任根 |
| `/internal/update/manager.go` | 更新状态机、事件、启动自动检查、下载/重启 | 更新（FLOW_ID：UPDATE_CHECK_001、UPDATE_INSTALL_001） |
| `/internal/update/provider.go` | 发布页公开地址 Provider：检查与流式下载，签名 fail-closed | 更新包选择与校验 |
| `/internal/update/web_lookup.go` | 读取 `SHA256SUMS.txt`、挑选安装程序/压缩包、下载 `.sig`、版本比较 | 免 API 限额的版本发现 |
| `/internal/update/installer.go` | 下载安装程序到临时目录、复核 SHA-256/签名、启动向导并退出 | 安装向导（FLOW_ID：UPDATE_INSTALL_001） |
| `/internal/update/live_test.go` | 可选联网验证（`AIDM_LIVE_UPDATE=1`） | 测试 |
| `/internal/update/status.go` | 前端更新状态 DTO | 设置页更新模块 |
| `/internal/ai/client.go` | OpenAI Compatible HTTP 客户端、重试、超时、错误分类 | AI 调用 |
| `/internal/ai/prompts.go` | 生成/评分/复核系统提示词 | 生成与评分质量 |
| `/internal/ai/parse.go` | 容错 JSON 提取、域名/评分解析 | AI 输出解析 |
| `/internal/ai/dimensions.go` | 六维评分的嵌套/平铺/数组/别名兼容解析 | AI 输出解析 |
| `/internal/ai/generate.go` | 生成请求与结果去重 | 生成 |
| `/internal/ai/score.go` | 评分请求与输入域名过滤 | 评分 |
| `/internal/ai/types.go` | AI 数据结构、错误、退避 | AI 契约 |
| `/internal/ai/ai_test.go` | HTTP/解析/错误测试 | 测试 |
| `/internal/checker/checker.go` | 查询器统一接口与结果状态 | 注册商扩展 |
| `/internal/checker/aliyun.go` | 阿里云 CheckDomain 官方 SDK 实现、错误分类、超时/重试 | 真实查询（FLOW_ID：MINER_LOOP_001） |
| `/internal/checker/mock.go` | 明确标注的测试模拟查询与配置校验 | 模拟测试 |
| `/internal/checker/aliyun_test.go` | 阿里云响应/错误分类测试 | 测试 |
| `/internal/backup/backup.go` | 备份清单、创建、校验、设置读取 | 备份（FLOW_ID：DATA_BACKUP_001） |
| `/internal/backup/archive.go` | ZIP 写入、数据库提取、哈希校验 | 备份文件安全 |
| `/internal/backup/validate.go` | 备份 SQLite 完整性与版本校验 | 恢复前校验 |
| `/internal/backup/backup_test.go` | 备份合并/覆盖测试 | 测试 |
| `/internal/config/settings.go` | 非敏感设置结构、默认值、规范化、启动窗口枚举与窗口边界的校验迁移、更新检查开关迁移 | 所有设置（FLOW_ID：SETTINGS_SAVE_001、STARTUP_WINDOW_001、UPDATE_CHECK_001） |
| `/internal/config/window.go` | 启动窗口模式常量、WindowBounds 结构与合法性/归一化 | 启动窗口（FLOW_ID：STARTUP_WINDOW_001） |
| `/internal/config/numbers.go` | 设置规范化使用的数值钳制辅助函数 | 设置规范化 |
| `/internal/config/store.go` | 设置原子读写、Update 回调 | 设置持久化 |
| `/internal/config/settings_test.go` | 设置规范化/持久化测试 | 测试 |
| `/internal/config/window_test.go` | 启动窗口默认值、迁移、窗口边界与持久化测试 | 测试（FLOW_ID：STARTUP_WINDOW_001） |
| `/internal/config/paths.go` | 用户配置/数据/备份/日志目录 | 本地路径 |
| `/internal/credentials/manager.go` | Windows Credential Manager/macOS Keychain 封装 | 密钥安全 |
| `/internal/credentials/manager_test.go` | 内存后端测试 | 测试 |
| `/internal/domain/validate.go` | 域名清洗、IDN→Punycode、长度/字符/后缀校验 | 格式强校验 |
| `/internal/domain/validate_test.go` | 域名规则测试 | 测试 |
| `/internal/exporter/export.go` | TXT/CSV 导出、CSV 注入防护 | 导出（FLOW_ID：DATA_EXPORT_001） |
| `/internal/exporter/xlsx.go` | 原生 OOXML `.xlsx` 写出（无第三方依赖） | 导出（FLOW_ID：DATA_EXPORT_001） |
| `/internal/exporter/xlsx_read.go` | `.xlsx` 读取：共享字符串、首个工作表、首个非空单元格 | 导入（FLOW_ID：DATA_IMPORT_001） |
| `/internal/exporter/import.go` | TXT/CSV/XLSX 读取与去重 | 导入（FLOW_ID：DATA_IMPORT_001） |
| `/internal/exporter/export_test.go` | 导入导出测试 | 测试 |
| `/internal/assets/assets.go` | 嵌入应用/托盘图标 PNG | 图标 |
