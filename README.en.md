# AI Domain Miner / AI 域名挖掘器

<p align="center">
  <strong>简体中文（默认）</strong> ·
  <a href="README.en.md">English</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.zh-TW.md">繁體中文</a>
</p>

> 默认文档语言：**简体中文**。其他语言为翻译版本，如有差异以中文说明为准。

一个用自然语言驱动 AI 生成域名、调用阿里云 CheckDomain 查询可注册状态并进行 AI 评分的 Windows/macOS/Linux 桌面工具。

![主界面](docs/screenshot-main.png)

## 核心功能

- 自然语言提示词 → AI 批量生成 → Go 校验/规范化 → 历史永久去重 → 阿里云查询 → AI 评分 → 持续循环。
- 阿里云官方 CheckDomain SDK，Worker Pool、统一 QPS 限流、超时、重试和致命错误暂停。
- 只对可注册域名评分，0–10 分、中文含义、推荐理由、潜在缺点，可选独立二次复核。
- SQLite 本地分页、七类结果视图、筛选/搜索/排序、多选、批量复制/导出/重查/重评。
- TXT/CSV 导入导出、ZIP 完整备份、合并/覆盖恢复，覆盖前自动备份。
- 系统托盘、关闭/最小化行为、延迟休眠释放 WebView、开机启动、单实例。
- AI 服务商预设：MiniMax、OpenAI、DeepSeek、通义千问、Moonshot、自定义 OpenAI 兼容。
- API Key 只保存在 Windows Credential Manager / macOS Keychain，不写入日志、备份或前端。
- 软件更新使用 GitHub Releases API，SHA-256 + Ed25519 校验，保留用户数据库和配置。

## 下载

最新正式版本：

https://github.com/TaoJinGe/ai-domain-miner/releases/latest

- Windows x64：正常安装版（推荐，当前用户，无需管理员）或绿色免安装 ZIP。
- Windows ARM64：安装版或绿色 ZIP。
- macOS Universal：DMG 或 ZIP。
- Linux x64：`tar.gz`，解压后运行 `ai-domain-miner`。

系统要求：Windows 10/11 x64 + WebView2；macOS 12+；Linux GTK4 / WebKitGTK 6.0。

## 构建

```bash
# Windows
wails3 dev
wails3 build

# 校验
go test ./...
cd frontend && npm run typecheck && npm run build
```

完整开发、发布、签名和索引说明见 [README.md](README.md) 与 [AGENTS.md](AGENTS.md)。

## 安全与限制

- 只调用阿里云 CheckDomain 查询接口，绝不自动购买或注册域名。
- AI 评分是主观品牌评价，不代表真实市场价值或注册状态。
- 只从本仓库 Releases 下载；更新包有 SHA-256 与 Ed25519 校验。
- Windows Authenticode / Apple Developer 代码签名尚未配置，SmartScreen 或 Gatekeeper 可能提示。
- macOS 与 Linux 由 GitHub Actions 构建；尚未在实体设备上完成全部人工回归。

## License

MIT
