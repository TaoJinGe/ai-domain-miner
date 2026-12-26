# ROOT_MAP_2 —— 前端、构建、工具与文档

本文件覆盖 Vue 前端、Wails 构建资产、设计源文件、测试工具和文档。
后端索引见 `ROOT_MAP_1.md`。

## 前端根

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/frontend/index.html` | Vite HTML 入口与图标引用 | 页面加载 |
| `/frontend/package.json` | 固定前端依赖与构建脚本 | 前端构建 |
| `/frontend/package-lock.json` | npm 锁文件 | 依赖可复现 |
| `/frontend/tsconfig.json` | TypeScript 严格类型配置 | 类型检查 |
| `/frontend/vite.config.ts` | Vite + Wails 插件配置 | 开发/构建 |
| `/frontend/.npmrc` | npm 镜像配置（仅安装源，不含密钥） | 依赖安装 |
| `/frontend/bindings/` | Wails 自动生成绑定，禁止手改 | 前端调用 Go |
| `/frontend/public/logo.svg` | 主界面/HTML favicon 使用的同一 Logo | 图标显示 |

## frontend/src

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/frontend/src/` | Vue 源码目录，负责应用编排、API 封装、类型、工具与界面 | 全部前端行为 |
| `/frontend/src/components/` | 通用界面组件目录，负责标题栏、提示词、统计、结果表格、弹窗 | 主界面 UI |
| `/frontend/src/components/settings/` | 设置分类组件目录，负责常规/API/生成/限制/更新/数据表单 | 设置 UI |
| `/frontend/src/styles/` | 原生 CSS 目录，负责主题、布局、表格、弹窗 | 全站视觉 |
| `/frontend/src/utils/` | 前端格式化/状态工具目录 | 展示辅助 |
| `/frontend/src/types/` | 前端 UI 类型目录 | 类型安全 |
| `/frontend/src/main.ts` | 创建 Vue 应用、加载全部样式 | 入口 |
| `/frontend/src/App.vue` | 应用编排：bootstrap、事件、提示词自动保存、窗口动作 | 全部 UI（FLOW_ID：APP_BOOTSTRAP_001、SETTINGS_PROMPT_AUTOSAVE_001） |
| `/frontend/src/api.ts` | 绑定/事件/类型统一出口，含 update:state | 前后端契约 |
| `/frontend/src/env.d.ts` | Vue/Vite 类型声明 | 类型检查 |
| `/frontend/src/types/ui.ts` | Tab/筛选/Toast/Sort 类型与常量 | 表格与筛选 |
| `/frontend/src/utils/format.ts` | 数字/时间/字节/评分配色格式化 | 展示 |
| `/frontend/src/utils/status.ts` | 注册状态中文标签与样式类 | 状态展示 |

## frontend/src/components

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/frontend/src/components/AppTitleBar.vue` | 自定义标题栏、Logo、设置/最小化/最大化/关闭 | 窗口交互（FLOW_ID：WINDOW_MINIMIZE_001、TRAY_CLOSE_HIDE_001） |
| `/frontend/src/components/PromptPanel.vue` | 提示词输入、自动保存提示、后缀选择入口、开始/暂停/继续/停止 | 挖掘控制（FLOW_ID：MINER_START_001、MINER_PAUSE_001、MINER_RESUME_001、MINER_STOP_001、SUFFIX_PICK_001） |
| `/frontend/src/components/SuffixPicker.vue` | 首页后缀多选弹层，勾选项优先于提示词后缀 | 生成约束（FLOW_ID：SUFFIX_PICK_001） |
| `/frontend/src/composables/useGenerationLimits.ts` | 首页后缀/长度读写组合逻辑，写回设置并提示 | 生成约束（FLOW_ID：SUFFIX_PICK_001、GEN_LENGTH_001） |
| `/frontend/src/components/StatsBar.vue` | 十项实时统计 | 运行状态展示 |
| `/frontend/src/components/ResultsPanel.vue` | 结果页数据加载、分页、选择、批量动作、刷新 | 结果表格（FLOW_ID：DOMAIN_LIST_001） |
| `/frontend/src/components/ResultsTabs.vue` | 七类数据标签与数量、导出入口 | 筛选 |
| `/frontend/src/components/FilterBar.vue` | 域名搜索、评分/长度范围、状态筛选 | 筛选 |
| `/frontend/src/components/DomainTable.vue` | 表格、排序、多选、双击复制、打开注册商 | 结果展示（FLOW_ID：DOMAIN_BATCH_COPY_001、DOMAIN_OPEN_REGISTRATION_001） |
| `/frontend/src/components/BatchBar.vue` | 批量复制/导出/重查/重评入口 | 批量操作（FLOW_ID：DOMAIN_BATCH_COPY_001、MINER_MANUAL_REQUERY_001） |
| `/frontend/src/components/PaginationBar.vue` | 数据库分页与每页数量 | 大数据浏览 |
| `/frontend/src/components/StatusBar.vue` | 状态、API 配置、速度、记录数、版本 | 底部状态 |
| `/frontend/src/components/BaseIcon.vue` | 统一 SVG 图标组件 | 视觉 |
| `/frontend/src/components/SettingsDialog.vue` | 设置弹窗、分类导航（含软件更新）、保存/测试连接 | 设置（FLOW_ID：SETTINGS_SAVE_001、UPDATE_CHECK_001） |
| `/frontend/src/components/ConfirmDialog.vue` | 二次确认弹窗 | 删除/覆盖确认 |
| `/frontend/src/components/ToastHost.vue` | 非阻塞提示 | 反馈 |

## 设置子组件

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/frontend/src/components/settings/GeneralSettings.vue` | 主题、启动窗口、关闭/最小化、托盘休眠、开机启动 | 常规设置（FLOW_ID：AUTOSTART_001、STARTUP_WINDOW_001） |
| `/frontend/src/components/settings/AliyunSettings.vue` | 阿里云 AK/Endpoint/QPS/并发/超时/测试，获取 API 与官方文档 | 查询设置（FLOW_ID：SETTINGS_ALIYUN_HELP_001） |
| `/frontend/src/components/settings/AISettings.vue` | OpenAI Compatible 配置、模型公司预设、模型建议、Token、评分复核、测试 | AI 设置（FLOW_ID：SETTINGS_AI_PRESET_001） |
| `/frontend/src/components/settings/GenerationSettings.vue` | 后缀/长度/字符限制、自定义生成/评分提示词 | 生成规则 |
| `/frontend/src/components/settings/LimitsSettings.vue` | 扫描数/时间/高分目标/Token/错误阈值 | 运行限制 |
| `/frontend/src/components/settings/DataSettings.vue` | 数据库位置、导入导出、备份恢复、清理 | 数据管理（FLOW_ID：DATA_IMPORT_001、DATA_EXPORT_001、DATA_BACKUP_001、DATA_RESTORE_001） |
| `/frontend/src/components/settings/UpdateSettings.vue` | 当前/最新版本、实时进度、更新日志、立即更新、发布页 | 软件更新（FLOW_ID：UPDATE_CHECK_001、UPDATE_INSTALL_001、UPDATE_MANUAL_DOWNLOAD_001） |

## 样式

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/frontend/src/styles/theme.css` | 全局 CSS 变量、浅/深色、基础控件 | 全站视觉 |
| `/frontend/src/styles/layout.css` | 应用主布局、标题栏、统计、结果区 | 全局布局 |
| `/frontend/src/styles/prompt.css` | 提示词面板与操作按钮 | 提示词 UI |
| `/frontend/src/styles/chrome.css` | 分页条、状态栏、响应式规则 | 底部区域 |
| `/frontend/src/styles/table.css` | 域名表格、状态胶囊、评分样式 | 结果表格 |
| `/frontend/src/styles/dialog.css` | 设置弹窗、确认框、Toast | 弹窗 UI |

## 构建、设计与工具

| 路径 | 说明 | 影响 |
| --- | --- | --- |
| `/build/` | Wails 构建资产目录，负责产品元数据、平台任务、图标与安装包模板 | 构建/打包 |
| `/assets/` | Logo 设计源目录，`logo.svg` 是唯一设计源，其他格式由它导出 | 全平台图标 |
| `/tools/` | 开发测试工具目录，仅本地联调使用，不打包 | 模拟 AI 测试 |
| `/docs/` | 文档与四类索引目录 | 后续维护导航 |
| `/build/config.yml` | Wails 产品信息、版本、开发服务器配置 | 构建/安装包 |
| `/build/Taskfile.yml` | 通用构建、依赖安装、绑定生成、图标生成 | 构建流程 |
| `/build/windows/Taskfile.yml` | Windows 原生构建、syso、NSIS/MSIX | Windows 构建 |
| `/build/windows/info.json` | EXE 版本资源（当前 1.0.50） | 文件属性 |
| `/build/windows/wails.exe.manifest` | Windows 清单、DPI、普通权限 | Windows 启动 |
| `/build/windows/icon.ico` | EXE/安装包图标（由 Logo 生成） | 图标 |
| `/build/windows/nsis/` | NSIS 安装包脚本（Wails 备用） | 安装包 |
| `/build/windows/inno/` | Inno Setup 6 正式安装包脚本、中英双语语言配置与向导图片 | Windows 安装包 |
| `/build/windows/msix/` | MSIX 清单模板 | MSIX 打包 |
| `/build/darwin/` | macOS Info.plist、icons.icns、打包任务 | macOS 构建（未人工实测） |
| `/build/linux/` | Linux AppImage/deb/rpm 任务、桌面文件 | Linux 构建（CI 构建） |
| `/build/appicon.png` | Wails 图标生成输入（来自 Logo 1024） | 全平台图标 |
| `/assets/logo.svg` | **唯一 Logo 设计源文件** | 所有图标 |
| `/assets/logo-template.svg` | macOS 菜单栏单色模板源 | 托盘模板 |
| `/assets/logo-1024.png` | Logo 高清导出 | 图标生成 |
| `/assets/logo-template-1024.png` | 单色模板高清导出 | 托盘模板 |
| `/internal/assets/` | 嵌入 EXE/托盘的 Logo PNG（16–1024）与单色模板文件 | 运行时图标 |
| `/tools/mock-ai-server.mjs` | 仅本地测试的 OpenAI Compatible 模拟服务 | 联调（不打包） |
| `/tools/release-manifest/` | 生成 SHA256SUMS.txt 与更新包 Ed25519 签名 | 发布 |
| `/tools/release-notes/` | 从版本说明与实际 Assets 生成中文 Release 页（折叠日志 + 分类下载） | 发布页面 |
| `/tools/setversion/` | 同步 VERSION、构建元数据与 macOS plist 版本 | 发布 |
| `/docs/releases/` | 各正式版本的发布说明源文件（旧版扁平 `.md`） | Release 页面内容 |
| `/docs/releases/<tag>/README.md` | 多语言发布说明目录；中文为默认，含 en/es/zh-TW/ja 翻译 | Release 页面内容 |
| `/docs/todo/` | 未完成开发任务清单；编号唯一，含目标、步骤与验收标准 | 开发流程 |
| `/docs/todo/completed/` | 已完成任务归档；保留历史，不覆盖同名任务 | 开发流程 |
| `/README.en.md` | English README | 多语言介绍 |
| `/README.es.md` | README en español | 多语言介绍 |
| `/README.ja.md` | 日本語 README | 多语言介绍 |
| `/README.zh-TW.md` | 繁體中文 README | 多语言介绍 |
| `/docs/screenshot-main.png` | README 主界面截图 | 文档 |
| `/docs/PROJECT_AGENTS.md` | 项目技术栈、命令、红线 | 后续 AI 开发 |
| `/docs/root/` | 一级文件索引（本文件） | 导航 |
| `/docs/tree/` | 目录级文件索引 | 导航 |
| `/docs/flow-root/` | 功能域总览 | 导航 |
| `/docs/flow-tree/` | 功能链路详情 | 导航 |
