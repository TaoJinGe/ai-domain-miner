# AI Domain Miner v1.0.48

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh-TW.md">繁體中文</a> ·
  <strong>日本語</strong>
</p>

[正式 Release に戻る](https://github.com/TaoJinGe/ai-domain-miner/releases/tag/v1.0.48)

## 新機能

- 照会は中断後に再開できます。途中で終了しても完了分は保持され、次回は残りだけを処理します。

## 修正

- 再実行で分類済みドメインが待機に戻る問題を修正。
- 中断後に完了状況が分からない問題を修正。

## 改善

- pending / failed / unknown のみ再キュー。
- 完了済みカテゴリは「完了済み」と通知。
- 各バッチを即座に保存。
