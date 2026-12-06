# AI Domain Miner / AI 域名挖掘器

<p align="center">
  <a href="README.md">简体中文（默认）</a> ·
  <strong>English</strong> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a>
</p>

> Default documentation language: **Simplified Chinese**. Translations may lag behind; the Chinese README is authoritative.

A Windows / macOS / Linux desktop tool that uses natural-language prompts to generate domains, checks availability through Alibaba Cloud CheckDomain, and scores registrable domains with AI.

![Main window](docs/screenshot-main.png)

## Highlights

- Natural-language prompt → AI batch generation → Go validation/normalization → permanent history dedupe → Alibaba Cloud lookup → AI scoring → continuous loop.
- Official Alibaba Cloud CheckDomain SDK with a worker pool, global QPS limiter, timeouts, retries and fatal-error pause.
- Only registrable domains are scored (0–10), with Chinese meaning, recommendation reason, weaknesses and optional independent review.
- SQLite-backed pagination, seven result views, search/filter/sort, multi-select, batch copy/export/requery/rescore.
- TXT/CSV import and export, ZIP full backup, merge/overwrite restore with automatic pre-restore backup.
- System tray, close/minimize policies, delayed sleep that releases WebView, autostart and single-instance mode.
- AI provider presets: MiniMax, OpenAI, DeepSeek, Qwen, Moonshot and custom OpenAI-compatible endpoints.
- API keys are stored only in Windows Credential Manager / macOS Keychain, never in logs, backups or frontend code.
- In-app updates use the GitHub Releases API with SHA-256 + Ed25519 verification and preserve user data.

## Download

Latest stable release:

https://github.com/TaoJinGe/ai-domain-miner/releases/latest

- Windows x64: installer (recommended; default path `C:\Program Files (x86)\AI Domain Miner`, administrator rights required; Chinese is the default installer language and English is selectable) or portable ZIP.
- Windows ARM64: installer or portable ZIP.
- macOS Universal: DMG or ZIP.
- Linux x64: extract the `tar.gz` and run `ai-domain-miner`.

Requirements: Windows 10/11 x64 + WebView2; macOS 12+; Linux GTK4 / WebKitGTK 6.0.

## Build

```bash
wails3 dev
wails3 build

go test ./...
cd frontend && npm run typecheck && npm run build
```

See [README.md](README.md) (Simplified Chinese) and [AGENTS.md](AGENTS.md) for the full development, release, signing and index instructions.

## Security and limitations

- Only the Alibaba Cloud CheckDomain query API is used; domains are never purchased or registered automatically.
- AI scores are subjective brand assessments, not real market value or registration status.
- Download only from this repository's Releases; update packages are verified with SHA-256 and Ed25519.
- Windows Authenticode and Apple Developer code signing are not configured yet, so SmartScreen or Gatekeeper warnings may appear.
- macOS and Linux are built by GitHub Actions; full physical-device regression testing is still pending.

## License

MIT
