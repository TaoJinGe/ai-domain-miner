# AI Domain Miner v1.0.51

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.51)

## 新機能

- Windows ではセットアッププログラムをダウンロードし、「インストーラーを実行」でセットアップウィザードが開きます。ウィザード中にアプリを終了してもインストールは継続します。
- インストーラーにも Ed25519 署名を付け、実行前に SHA-256 と署名の両方を検証します。

## 修正

- `api 403 API rate limit exceeded` で更新確認が必ず失敗する問題を修正。確認とダウンロードは公開リリース URL を使い、時間あたり 60 回の API 枠を消費しません。
- 共有 IP やキャリア NAT で失敗する問題を修正。
- インストーラーに署名がなくポータブル版へ戻る問題を修正。

## 改善

- `api.github.com` を使わず、固定名の `SHA256SUMS.txt` と `.sig` のみ取得。
- インストーラーを優先し、署名がない旧版はポータブル版へ自動フォールバック。
- ダウンロード後に再検証し、失敗時は一時ファイルを削除。
- インストーラー起動後はアプリを自動終了。
- バージョン比較を数値セグメント単位に変更。
