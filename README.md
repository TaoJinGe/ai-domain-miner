# AI 域名挖掘器 / AI Domain Miner

<p align="center">
  <strong>简体中文（默认）</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

> 默认文档语言：**简体中文**。其他语言为翻译版本，如有差异以中文说明为准。

> 输入一段自然语言需求，持续生成域名、调用阿里云 CheckDomain 批量查询可注册状态，并用 AI 严格评分。
> 本地 SQLite 永久去重，支持暂停/继续、托盘休眠、导入导出与完整备份恢复。

![主界面](docs/screenshot-main.png)

## 功能概览

- **自然语言挖掘**：AI 按业务定位、受众、行业词、缩写、品牌风格与硬性限制批量生成域名。
- **Go 后端强校验**：小写化、空格清理、后缀规范化、IDN → Punycode、长度/字符限制、永久去重。
- **阿里云 CheckDomain**：官方 Go SDK，Worker Pool、统一限流、网络重试与指数退避；区分可注册、已注册、保留、溢价、查询失败、未知。
- **API 获取入口**：阿里云设置页可一键打开 AccessKey 管理页和 CheckDomain 官方文档，不需要手工搜索链接。
- **AI 服务商预设**：MiniMax、OpenAI、DeepSeek、通义千问、Moonshot 和自定义 OpenAI 兼容；自动填 Base URL 与常用模型建议。
- **只评分可注册域名**：0–10 分、保留一位小数，返回中文含义、推荐理由、潜在缺点；可开启独立二次复核。
- **持续自动循环**：生成 → 校验 → 查询 → 评分 → 下一轮。连续低命中时自动更换命名方向。
- **大数据表格**：SQLite 分页、七类标签、排序、搜索、评分/长度/状态筛选、多选、批量复制/导出/重查/重评。
- **运行限制**：最大扫描数、最大运行时间、目标高分数量、Token 预算、连续错误阈值，达到即自动暂停。
- **本地优先**：无服务器、无登录、无 Electron。API Key 只存 Windows Credential Manager / macOS Keychain。
- **托盘与休眠**：关闭/最小化行为可配置；休眠会暂停任务并销毁 WebView 窗口，只保留轻量托盘进程。
- **数据安全**：SQLite WAL、事务写入、未完成队列恢复、ZIP 一致性快照备份、合并/覆盖恢复（覆盖前自动备份）。
- **诊断日志**：设置 → 数据管理可导出 ZIP，包含滚动运行日志、AI 请求耗时/错误、引擎状态和脱敏摘要，便于排查卡住或接口失败。
- **单实例 + 开机启动**：重复启动唤醒已有窗口；开机启动默认关闭，且不会自动开始消耗 API。
- **软件更新**：设置内检查 GitHub Releases 正式版本，显示更新日志与下载进度；安装包使用 SHA-256 + Ed25519 校验，更新保留本地配置、数据库与凭据。

## 技术栈（版本固定）

| 层 | 技术 | 版本 |
| --- | --- | --- |
| 桌面框架 | Wails | `v3.0.0` |
| 后端 | Go | `1.26.0`（开发机 1.26.4） |
| 前端 | Vue 3 + TypeScript | `3.5.46` / `5.9.3` |
| 构建 | Vite | `8.4.1` |
| SQLite | `modernc.org/sqlite`（纯 Go） | `v1.53.0` |
| 阿里云 SDK | `domain-20180129/v5` | `v5.0.1` |
| 系统凭据 | `github.com/zalando/go-keyring` | `v0.2.6` |
| 图标 | 原创 SVG + 导出 PNG/ICO/ICNS | `assets/logo.svg` |

Go 依赖锁定在 `go.mod`/`go.sum`；前端依赖锁定在 `frontend/package.json` 与 `package-lock.json`。

## 项目结构

```text
.
├── main.go                    Wails 应用入口、单实例、资源嵌入
├── internal/
│   ├── app/                   控制器、绑定服务、窗口、托盘、事件合并
│   ├── ai/                    OpenAI Compatible 客户端、提示词、JSON 解析
│   ├── checker/               查询接口、阿里云 SDK 实现、显式模拟实现
│   ├── miner/                 自动挖掘状态机、限流、Worker Pool、评分
│   ├── store/                 SQLite 结构、分页查询、队列、恢复
│   ├── backup/                ZIP 快照、校验、提取
│   ├── exporter/              TXT / CSV 导入导出
│   ├── config/                设置、路径、JSON 持久化
│   ├── credentials/           Windows / macOS 系统凭据封装
│   ├── domain/                域名规范化、IDN、格式校验
│   ├── update/                GitHub Releases 检查、签名校验、Wails 更新器
│   └── assets/                构建用图标字节嵌入
├── frontend/                  Vue 3 + TypeScript + Vite
├── build/                     Wails 构建配置、图标、平台元数据
├── assets/                    Logo 设计源文件与多尺寸 PNG
├── tools/mock-ai-server.mjs   仅测试用的本地 OpenAI Compatible 模拟服务
├── tools/release-manifest/    SHA256SUMS 与 Ed25519 签名工具
├── tools/setversion/           发布前同步版本元数据
├── .github/workflows/         标签触发的正式发布流水线
├── docs/                      README 截图、AI 索引协议文档
├── Taskfile.yml               Wails 任务入口
└── AGENTS.md                  后续 AI 开发必须遵守的技术与索引约束
```

更细的文件/功能链路索引见 `docs/root/`、`docs/tree/`、`docs/flow-root/`、`docs/flow-tree/`。

## Windows 开发与运行

### 前置条件

- Windows 10/11 + Microsoft Edge WebView2 Runtime（系统一般已安装）
- Go **1.26+**
- Node.js **24+** 与 npm
- Wails 3 CLI：

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
wails3 version
```

本项目在 Windows 上使用 `CGO_ENABLED=0`，不要求安装 gcc。

### 安装依赖

```powershell
cd frontend
npm install
cd ..
go mod download
```

### 开发模式

```powershell
wails3 dev
```

### 构建可执行文件

```powershell
wails3 build
```

产物：`bin\ai-domain-miner.exe`。构建会：

1. 生成 TypeScript bindings；
2. `vue-tsc --noEmit && vite build`；
3. 从 `build/windows/icon.ico` 生成 `.syso`；
4. 以 `-tags production` 编译并裁剪符号。

### 打包安装程序

安装程序使用 Inno Setup 6，默认安装到 `C:\Program Files (x86)\AI Domain Miner`，用户可在向导中浏览到 D 盘或其他目录。启动安装向导时会先选择语言，默认简体中文，也可以切换为 English。

```powershell
wails3 task windows:build ARCH=amd64
wails3 generate webview2bootstrapper -dir build\windows\inno
& "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe" `
  /DMyAppVersion=1.0.50 `
  /DMyArch=x64compatible `
  /DMyArchShort=amd64 `
  build\windows\inno\setup.iss
```

需要 Inno Setup 6（`ISCC.exe`）。安装包默认请求管理员权限，并会为当前用户授予应用目录修改权限，以便应用内自动更新。绿色免安装 ZIP 不要求管理员权限。

### 版本与正式发布

当前应用版本从仓库根目录的 `VERSION` 文件嵌入，打包元数据由以下命令同步：

```powershell
go run ./tools/setversion 1.0.50
```

正式发布只由标签触发，普通代码推送不会产生版本：

```powershell
git tag -a v1.0.50 -m "AI Domain Miner v1.0.50"
git push origin v1.0.50
```

GitHub Actions 会完成：

1. Windows x64 / ARM64 构建与 Inno Setup 安装包；
2. macOS Universal `.app`、DMG；
3. Linux x64 可执行文件与 `tar.gz`；
4. SHA-256 清单和每个更新包的 Ed25519 签名；
5. 上传到本仓库 Releases 并生成 Release 页面。

Release 页面由 `tools/release-notes` 生成：读取 `docs/releases/<tag>.md` 的「新增功能 / 问题修复 / 优化改进」三段，结合本次实际构建的 Assets 自动生成中文折叠日志、Windows/macOS/Linux 分类下载区和安装/更新/安全说明。不会再出现指向未构建文件或需要用户辨认英文文件名的链接。

发布仓库：https://github.com/TaoJinGe/ai-domain-miner

- 首个正式版本：https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.0
- v1.0.1 更新通道修复：https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.1
- v1.0.2 阿里云 API 快捷入口：https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.2
- 当前推荐版本：https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.50

源码与发布产物在同一个公开仓库。签名私钥只存在于 GitHub Actions Secret `UPDATE_SIGNING_KEY`，不会进入源码、Release 资产或客户端。

## macOS 构建与打包

macOS 端代码与 Windows 共用 Go/Vue 代码；但**本机 Windows 环境无法交叉编译 Wails/macOS**，以下步骤需在真实 macOS 上执行：

```bash
xcode-select --install
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
cd frontend && npm install && cd ..

# 开发
wails3 dev

# 构建 .app（在 macOS 上原生编译）
wails3 build

# 打包 .app / DMG 等（按 build/darwin/Taskfile.yml）
wails3 package
```

- 托盘使用 macOS 菜单栏 template icon（`internal/assets/logo-template-32.png`）。
- 凭据使用 macOS Keychain。
- 开机启动使用 Wails 3 的 macOS 登录项实现，不要求管理员权限。
- GitHub Actions 使用 macOS 15 运行器构建 arm64 + amd64 Universal 应用；本机 Windows 环境无法交叉编译 macOS。
- **macOS 构建、托盘、Keychain、登录项、Gatekeeper 与窗口行为尚未在实体 Mac 上人工实测**，代码与 CI 构建按跨平台 API 实现。

## Linux 构建

Linux 使用 Wails 3 原生 CGO 构建（GTK4 / WebKitGTK 6.0）：

```bash
sudo apt-get install -y libgtk-4-dev libwebkitgtk-6.0-dev libsoup-3.0-dev \
  libayatana-appindicator3-dev libx11-dev pkg-config build-essential
wails3 build
```

发布流水线生成 `linux-amd64.tar.gz`，解压后直接运行 `ai-domain-miner`。Linux 桌面环境差异较大，尚未做实体发行版回归。

## 软件更新机制

应用只查询本仓库的**最新正式版本**（GitHub Releases `/releases/latest`），不读取预发布版本，也不爬网页。

- 设置 → 软件更新：当前版本、最新版本、更新日志、检查更新、立即更新、前往发布页面。
- 启动时自动检查默认开启，只检查不自动下载；可在设置中关闭。
- 更新包按 `windows/amd64`、`windows/arm64`、`darwin/arm64`、`darwin/amd64`、`linux/amd64` 选择。
- 下载时实时显示进度；安装前验证 `SHA256SUMS.txt` 和 `<asset>.sig` Ed25519 签名。
- 使用 Wails v3 内置 Updater 完成原子替换，更新失败不会删除当前可执行版本。
- 配置、SQLite 数据库、日志和系统凭据独立于安装目录，更新与覆盖安装不会清理用户数据。
- 未配置 Windows Authenticode 与 Apple Developer 证书，因此系统级 SmartScreen/Gatekeeper 提示仍可能存在；这不影响项目级 Ed25519 更新签名校验。Windows 签名证书配置见 [`docs/CODE_SIGNING.md`](docs/CODE_SIGNING.md)。

签名公钥固定在 `internal/update/constants.go`，私钥只存在于 GitHub Actions Secret `UPDATE_SIGNING_KEY`。客户端不包含 GitHub Token。

## 配置与安全

首次启动后，所有设置保存在：

- Windows：`%APPDATA%\AIDomainMiner\settings.json`
- macOS：`~/Library/Application Support/AIDomainMiner/settings.json`

SQLite 默认位于同目录 `data/domains.db`，备份位于 `backups/`。

**密钥处理**

- AI API Key 与阿里云 AccessKey Secret 只写入系统凭据存储：
  - Windows Credential Manager；
  - macOS Keychain。
- 密钥不会写入 `settings.json`、日志、ZIP 备份或前端代码。
- 打开「设置 → AI 接口 / 阿里云 API」填写后点击保存；测试连接不会保存草稿。
- 备份恢复时，密钥不会随备份迁移，仍使用当前机器的系统凭据。

## 测试

```powershell
# Go
go test ./internal/...
go vet ./internal/... .

# 前端
cd frontend
npm run typecheck
npm run build
```

覆盖的核心测试：

- 域名规范化、IDN/Punycode、长度/数字/连字符校验；
- AI 输出容错解析、JSON 代码块、评分裁剪、认证失败分类；
- SQLite 去重、分页、筛选、队列、提示词版本与旧评分标记；
- 自动挖掘完整循环、扫描限制、暂停/继续/停止、重启持久化、手动重查/重评；
- TXT/CSV 导入导出；
- ZIP 备份 → 校验 → 合并恢复 / 覆盖恢复；
- 系统凭据管理器封装（内存后端单元测试）；
- 更新版本迁移、GitHub Release 签名清单与更新器错误路径。

### 无真实密钥时的联调

项目提供**明确标注的本地模拟服务**，仅用于测试，不代表真实 AI 或注册状态：

```powershell
node tools/mock-ai-server.mjs
```

在设置中：

1. AI Base URL：`http://127.0.0.1:9292/v1`
2. AI API Key：任意非空测试值（例如 `test-key`）
3. 模型：`mock-model`
4. 阿里云 API → 查询通道：`模拟查询（仅测试，不反映真实注册状态）`

主界面会显示「模拟查询」徽标。切回阿里云模式并填写真实 AccessKey 后才会查询真实注册状态。

## 验证记录

| 项目 | 结果 |
| --- | --- |
| Windows 构建 | `wails3 build` 退出码 0；产物 `bin\ai-domain-miner.exe` |
| 前后端联调 | 本地 mock AI + 明确标注模拟查询，完成生成→去重→查询→评分→表格展示 |
| 暂停/继续/停止 | UI 与引擎状态一致；暂停后扫描数停止增长，继续后恢复 |
| 历史持久化 | 停止/重启后统计与域名保留；从未自动开始 API 任务 |
| 导入导出 | TXT/CSV 导入去重、CSV/TXT 导出测试通过 |
| 完整备份/恢复 | ZIP 校验、合并恢复、覆盖恢复、覆盖前安全备份测试通过 |
| 系统托盘/休眠 | 关闭隐藏到托盘；1 分钟后窗口销毁、WebView2 子进程为 0、再次启动恢复为暂停 |
| 开机启动 | 测试启用后注册表项含 `--silent`；关闭后删除；默认关闭 |
| 单实例 | 第二次启动退出，第一实例窗口被唤醒 |
| 外部 API | 无真实密钥，未据此伪造真实注册状态；真实 Aliyun/AI 入口保留 |
| GitHub Release | v1.0.0 / v1.0.1 / v1.0.2 / v1.0.3 / v1.0.4 / v1.0.5 / v1.0.6 / v1.0.7 / v1.0.8 / v1.0.9 / v1.0.10 / v1.0.11 / v1.0.12 / v1.0.13 / v1.0.14 / v1.0.15 / v1.0.16 / v1.0.17 / v1.0.18 / v1.0.19 / v1.0.20 / v1.0.21 / v1.0.22 / v1.0.23 / v1.0.24 / v1.0.25 / v1.0.26 / v1.0.27 / v1.0.28 / v1.0.29 / v1.0.30 / v1.0.31 / v1.0.32 / v1.0.33 / v1.0.34 / v1.0.35 / v1.0.36 / v1.0.37 / v1.0.38 / v1.0.39 / v1.0.40 / v1.0.41 / v1.0.42 / v1.0.43 / v1.0.44 / v1.0.45 / v1.0.46 / v1.0.47 / v1.0.48 / v1.0.49 / v1.0.50 标签触发 Actions，Windows x64/ARM64、macOS Universal、Linux x64 构建与公开 Release 发布 |
| 软件内更新 | v0.9.0 测试客户端检查到 v1.0.1 → 下载进度 → SHA-256/Ed25519 校验 → 重启替换；替换文件哈希与 Release 内 EXE 一致，prompt/设置/标记文件保留 |
| 手动覆盖安装 | v1.0.0/v1.0.1 NSIS 安装包静默安装退出码 0；启动成功，`%APPDATA%\AIDomainMiner` 数据库标记与提示词保留 |
| 阿里云 API 入口 | v1.0.2 设置页按钮分别打开阿里云 AccessKey 管理页和 CheckDomain 文档，系统默认浏览器实测成功 |
| AI 服务商预设 | v1.0.3 切换 MiniMax/OpenAI/DeepSeek 自动更新 Base URL 与默认模型；自定义模式保留当前值 |
| 仓库合并 | v1.0.4 源码与 Releases 合并到同一公开仓库；README 默认中文，可切换 English / 日本語 / 繁體中文 |
| macOS | GitHub Actions macOS 15 Universal 构建成功；未在实体 Mac 上人工验证 |
| Linux | GitHub Actions Ubuntu 24.04 GTK4 构建成功；未在实体 Linux 发行版上人工验证 |

### 模拟联调说明

`tools/mock-ai-server.mjs` 返回的域名、评分和“模拟查询”状态全部是假数据，仅用于验证流程。真实使用必须在设置中切换到 `阿里云 CheckDomain` 并配置有效 AccessKey。

## 性能实测（Windows）

测量环境：Windows 10 22H2 x64、1920×1080 @125%、Go 1.26.4、Wails 3.0.0。

| 指标 | 实测值 | 说明 |
| --- | --- | --- |
| 安装界面 | v1.0.50 Inno Setup 现代向导，启动时默认简体中文、可切换 English；默认英文目录 `C:\Program Files (x86)\AI Domain Miner`，路径右侧可直接下拉选择 C/D/E 等安装磁盘，也可浏览到 D 盘 |
| EXE 体积 | **约 21.3 MB**（v1.0.50） | 含前端资源、SQLite 驱动、图标；不含 WebView2 Runtime |
| 主进程空闲内存 | **约 32 MB** WorkingSet | 只有 Go 主进程 |
| 主界面总内存 | **约 338 MB** WorkingSet（主进程 + 6 个 WebView2 子进程） | 未达到 150 MB 目标；主要为 WebView2 多进程开销，未牺牲稳定性 |
| 空闲 CPU | **约 0.3%**（10 秒采样） | WebView2 + 应用合计 |
| 托盘休眠后主进程 | **约 31.5 MB** WorkingSet | 窗口与全部 WebView2 子进程已销毁，`MainWindowHandle=0` |
| 休眠后 WebView2 子进程 | **0 个** | 不是“假托盘”：主进程与托盘仍在，UI 资源已释放 |

> 体积、CPU 与休眠后内存达到目标；主界面总内存受 WebView2 进程模型影响，未达到 150MB 目标。
> 项目优先保证数据完整性和长时间稳定性。

## 重要说明

- 只调用阿里云 **CheckDomain** 查询接口，绝不自动购买/注册域名。
- AI 评分是主观品牌评价，**不代表真实市场价值、搜索量或商业成功概率**。
- 模拟查询结果只用于流程验证，不能当作真实注册状态。
- 已扫描域名默认不再自动查询；手动「重新查询」可刷新状态，旧评分可手动重新评分。
- 提交代码前请确认未包含真实密钥、数据库、备份、日志或构建产物。

## License

[MIT](LICENSE)
