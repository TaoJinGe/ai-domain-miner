# AI Domain Miner / AI ドメインマイナー

<p align="center">
  <a href="README.md">簡体字中国語（デフォルト）</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

> デフォルトのドキュメント言語は**簡体字中国語**です。翻訳版に差異がある場合は中国語版を優先します。

自然言語のプロンプトから AI がドメインを生成し、阿里雲 CheckDomain で登録可否を確認し、AI が評価する Windows / macOS / Linux デスクトップツールです。

![メイン画面](docs/screenshot-main.png)

## 主な機能

- 自然言語 → 一括生成 → Go による形式検証・正規化 → 履歴の永久重複排除 → 阿里雲検索 → AI 評価の自動ループ。
- 阿里雲公式 CheckDomain SDK、Worker Pool、QPS 制限、タイムアウト、再試行、致命的エラー時の一時停止。
- 登録可能なドメインだけを 0–10 で評価。意味、推薦理由、短所、任意の二次レビュー。
- SQLite によるページング、7 種類のビュー、検索・絞り込み・並べ替え、複数選択、一括コピー/書き出し/再検索/再評価。
- TXT/CSV 入出力、ZIP 完全バックアップ、マージ/上書き復元（上書き前に自動バックアップ）。
- トレイ、終了/最小化の動作、遅延スリープで WebView を解放、自動起動、単一インスタンス。
- AI プロバイダープリセット：MiniMax、OpenAI、DeepSeek、Qwen、Moonshot、カスタム OpenAI 互換。
- API キーは Windows Credential Manager / macOS Keychain にのみ保存。
- GitHub Releases による更新、SHA-256 + Ed25519 検証、ユーザーデータを保持。

## ダウンロード

最新の正式版：

https://github.com/TaoJinGe/ai-domain-miner/releases/latest

- Windows x64：インストーラー（推奨）またはポータブル ZIP
- Windows ARM64：インストーラーまたは ZIP
- macOS Universal：DMG または ZIP
- Linux x64：`tar.gz` を展開して `ai-domain-miner` を実行

要件：Windows 10/11 x64 + WebView2、macOS 12+、Linux GTK4 / WebKitGTK 6.0。

## ビルド

```bash
wails3 dev
wails3 build
go test ./...
cd frontend && npm run typecheck && npm run build
```

詳細は [README.md](README.md)（中国語）と [AGENTS.md](AGENTS.md) を参照してください。

## 安全上の注意

- 阿里雲 CheckDomain の検索のみを使用し、ドメインの購入・登録は行いません。
- AI 評価は主観的なブランド評価であり、実際の市場価値や登録状態ではありません。
- 本リポジトリの Releases からのみダウンロードしてください。
- Windows Authenticode / Apple Developer のコード署名は未設定のため、SmartScreen や Gatekeeper の警告が出る場合があります。
- macOS / Linux は GitHub Actions でビルドしていますが、実機での完全な回帰テストは未実施です。

## License

MIT
