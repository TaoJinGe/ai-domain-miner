# AI Domain Miner / AI 域名挖掘器

<p align="center">
  <a href="README.md">簡體中文（預設）</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <strong>繁體中文</strong> ·
  <a href="README.ja.md">日本語</a>
</p>

> 預設文件語言為**簡體中文**。其他語言為翻譯版本，如有差異以簡體中文說明為準。

以自然語言提示詞驅動 AI 產生網域、呼叫阿里雲 CheckDomain 查詢可註冊狀態，並由 AI 評分的 Windows / macOS / Linux 桌面工具。

![主畫面](docs/screenshot-main.png)

## 主要功能

- 自然語言 → AI 批次產生 → Go 格式驗證與正規化 → 歷史永久去重 → 阿里雲查詢 → AI 評分 → 持續循環。
- 阿里雲官方 CheckDomain SDK、Worker Pool、統一 QPS 限流、逾時、重試與致命錯誤暫停。
- 只對可註冊網域評分：0–10 分、中文含義、推薦理由、潛在缺點，可選獨立二次複核。
- SQLite 分頁、七類結果檢視、搜尋/篩選/排序、多選、批次複製/匯出/重查/重評。
- TXT/CSV 匯入匯出、ZIP 完整備份、合併/覆蓋還原（覆蓋前自動備份）。
- 系統匣、關閉/最小化行為、延遲休眠釋放 WebView、開機啟動、單一實例。
- AI 服務商預設：MiniMax、OpenAI、DeepSeek、Qwen、Moonshot、自訂 OpenAI 相容。
- API Key 只儲存在 Windows Credential Manager / macOS Keychain。
- GitHub Releases 更新，SHA-256 + Ed25519 驗證，保留使用者資料。

## 下載

最新正式版本：

https://github.com/TaoJinGe/ai-domain-miner/releases/latest

- Windows x64：安裝版（推薦）或免安裝 ZIP
- Windows ARM64：安裝版或 ZIP
- macOS Universal：DMG 或 ZIP
- Linux x64：解壓縮 `tar.gz` 後執行 `ai-domain-miner`

系統需求：Windows 10/11 x64 + WebView2、macOS 12+、Linux GTK4 / WebKitGTK 6.0。

## 建置

```bash
wails3 dev
wails3 build
go test ./...
cd frontend && npm run typecheck && npm run build
```

完整說明請見 [README.md](README.md)（簡體中文）與 [AGENTS.md](AGENTS.md)。

## 安全與限制

- 只使用阿里雲 CheckDomain 查詢，不會自動購買或註冊網域。
- AI 評分屬主觀品牌評價，不代表真實市場價值或註冊狀態。
- 請只從本倉庫 Releases 下載。
- 尚未設定 Windows Authenticode / Apple Developer 程式碼簽章，SmartScreen 或 Gatekeeper 可能提示。
- macOS / Linux 由 GitHub Actions 建置，尚未在實機完成完整回歸測試。

## License

MIT
